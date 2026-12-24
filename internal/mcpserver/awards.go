package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jstewart/jstlogger/internal/awards"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// Caps on the items in each of award_progress's lists. The most is more than
// any award has.
const (
	defaultItems = 100
	maxItems     = 400
)

type awardInput struct {
	Award    string   `json:"award" jsonschema:"DXCC, WAS, WAZ or WAC"`
	Band     string   `json:"band,omitempty" jsonschema:"count only this band, such as 20m; leave out for all bands"`
	Class    string   `json:"class,omitempty" jsonschema:"count only this kind of mode: phone, CW or digital; leave out for mixed, which is every mode"`
	Stations []string `json:"station_callsigns,omitempty" jsonschema:"count only QSOs made with these callsigns of the user's, for a log covering several locations; leave out for all"`
	Limit    int      `json:"limit,omitempty" jsonschema:"most items in each list: 100 unless given, and at most 400"`
}

type awardItem struct {
	Key  string `json:"key" jsonschema:"DXCC entity number, state abbreviation, zone number or continent code"`
	Name string `json:"name"`
}

type awardCount struct {
	Band      string `json:"band,omitempty" jsonschema:"left out for all bands"`
	Class     string `json:"class"`
	Worked    int    `json:"worked"`
	Confirmed int    `json:"confirmed"`
}

type awardSkipped struct {
	NoEntity    int `json:"no_entity" jsonschema:"QSOs with no known DXCC entity"`
	NoState     int `json:"no_state" jsonschema:"US QSOs with no known state"`
	NoZone      int `json:"no_zone" jsonschema:"QSOs with no valid CQ zone"`
	NoContinent int `json:"no_continent" jsonschema:"QSOs with no known continent"`
	Ineligible  int `json:"ineligible" jsonschema:"QSOs on a band, or through a satellite or repeater, that doesn't count"`
}

type skippedQSO struct {
	ID     int64  `json:"id"`
	Start  string `json:"start" jsonschema:"UTC start time"`
	Call   string `json:"call"`
	Band   string `json:"band,omitempty"`
	Reason string `json:"reason" jsonschema:"why the award leaves it out"`
}

type awardOutput struct {
	Award            string       `json:"award"`
	Band             string       `json:"band,omitempty" jsonschema:"left out for all bands"`
	Class            string       `json:"class"`
	Goal             int          `json:"goal" jsonschema:"confirmed items needed for the all-band award"`
	Worked           int          `json:"worked" jsonschema:"items worked, confirmed or not"`
	Confirmed        int          `json:"confirmed"`
	MissingCount     int          `json:"missing_count" jsonschema:"items never worked"`
	UnconfirmedCount int          `json:"unconfirmed_count" jsonschema:"items worked but not confirmed"`
	Truncated        bool         `json:"truncated" jsonschema:"whether missing or unconfirmed leaves some items out; ask for a higher limit to see them"`
	Unconfirmed      []awardItem  `json:"unconfirmed"`
	Missing          []awardItem  `json:"missing"`
	DeletedWorked    int          `json:"deleted_worked,omitempty" jsonschema:"deleted DXCC entities worked, not in the other counts"`
	DeletedConfirmed int          `json:"deleted_confirmed,omitempty"`
	Skipped          awardSkipped `json:"skipped" jsonschema:"QSOs on any band and in any mode left out of the counts, by reason"`
	SkippedQSOs      []skippedQSO `json:"skipped_qsos" jsonschema:"the QSOs behind the skipped counts, newest first, so the user can fix them in jstlogger"`
	SkippedTruncated bool         `json:"skipped_truncated" jsonschema:"whether skipped_qsos leaves some out; ask for a higher limit to see them"`
	Breakdown        []awardCount `json:"breakdown" jsonschema:"counts for every band and class with anything worked"`
}

// awardProgress is the award_progress tool.
func (s *server) awardProgress(ctx context.Context, _ *mcp.CallToolRequest, in awardInput) (*mcp.CallToolResult, awardOutput, error) {
	fail := func(err error) (*mcp.CallToolResult, awardOutput, error) { return nil, awardOutput{}, err }
	award, err := awards.ParseAward(in.Award)
	if err != nil {
		return fail(fmt.Errorf("%q is not an award this can track; use DXCC, WAS, WAZ or WAC", in.Award))
	}
	class := awards.Mixed
	if !isBlank(in.Class) {
		var ok bool
		if class, ok = awards.ParseClass(in.Class); !ok {
			return fail(fmt.Errorf("%q is not a class; use mixed, phone, CW or digital", in.Class))
		}
	}
	band, err := parseBand(in.Band)
	if err != nil {
		return fail(err)
	}
	if band != "" && !award.CountsBand(band) {
		return fail(fmt.Errorf("%s doesn't count for %s on its own; leave band out for all bands", band, award))
	}
	limit, err := pageLimit(in.Limit, defaultItems, maxItems)
	if err != nil {
		return fail(err)
	}
	var stations []string
	for _, st := range in.Stations {
		if !isBlank(st) {
			stations = append(stations, st)
		}
	}

	p, err := awards.CheckProgress(ctx, s.log, award, stations)
	if err != nil {
		return fail(err)
	}
	t, ok := p.Tally(band, class)
	if !ok {
		// Nothing on the band counts, so everything is missing.
		t = awards.Tally{Band: band, Class: class, Missing: award.Items()}
	}
	out := awardOutput{
		Award:            award.String(),
		Band:             band,
		Class:            class.String(),
		Goal:             p.Goal,
		Worked:           t.Worked,
		Confirmed:        t.Confirmed,
		MissingCount:     len(t.Missing),
		UnconfirmedCount: len(t.Unconfirmed),
		Truncated:        max(len(t.Missing), len(t.Unconfirmed)) > limit,
		Missing:          firstItems(t.Missing, limit),
		Unconfirmed:      firstItems(t.Unconfirmed, limit),
		DeletedWorked:    t.DeletedWorked,
		DeletedConfirmed: t.DeletedConfirmed,
		Skipped:          awardSkipped(p.Skipped),
		Breakdown:        []awardCount{},
	}
	if out.SkippedQSOs, out.SkippedTruncated, err = s.skippedQSOs(ctx, p, logbook.Filter{StationCallsigns: stations}, limit); err != nil {
		return fail(err)
	}
	for _, t := range p.Tallies {
		if t.Worked > 0 {
			out.Breakdown = append(out.Breakdown, awardCount{
				Band: t.Band, Class: t.Class.String(), Worked: t.Worked, Confirmed: t.Confirmed,
			})
		}
	}
	return nil, out, nil
}

// firstItems returns up to limit of items. It is never nil.
func firstItems(items []awards.Item, limit int) []awardItem {
	items = items[:min(len(items), limit)]
	out := make([]awardItem, 0, len(items))
	for _, it := range items {
		out = append(out, awardItem(it))
	}
	return out
}

// skippedQSOs returns up to limit of the QSOs matching e that p skipped,
// newest first, and whether there are more.
func (s *server) skippedQSOs(ctx context.Context, p awards.Progress, e logbook.Expr, limit int) ([]skippedQSO, bool, error) {
	byReason := map[awards.Reason][]logbook.AwardSlot{}
	var reasons []awards.Reason
	for _, sk := range p.SkippedSlots {
		if _, ok := byReason[sk.Reason]; !ok {
			reasons = append(reasons, sk.Reason)
		}
		byReason[sk.Reason] = append(byReason[sk.Reason], sk.Slot)
	}
	why := map[int64]awards.Reason{}
	var ids []int64
	for _, r := range reasons {
		found, err := s.log.AwardSlotIDs(ctx, e, byReason[r], limit)
		if err != nil {
			return nil, false, err
		}
		for _, id := range found {
			why[id] = r
		}
		ids = append(ids, found...)
	}
	out := []skippedQSO{}
	if len(ids) > 0 {
		qs, err := s.log.Index(ctx, logbook.Filter{IDs: ids}, logbook.DefaultSort, 0, limit)
		if err != nil {
			return nil, false, err
		}
		for _, q := range qs {
			out = append(out, skippedQSO{
				ID: q.ID, Start: q.StartUTC.UTC().Format(time.RFC3339), Call: q.Call, Band: q.Band, Reason: why[q.ID].String(),
			})
		}
	}
	sk := p.Skipped
	total := sk.NoEntity + sk.NoState + sk.NoZone + sk.NoContinent + sk.Ineligible
	return out, total > len(out), nil
}
