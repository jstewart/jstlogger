package mcpserver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// Caps on what one call returns, as it all goes into the agent's context.
const (
	defaultQSOs   = 25
	maxQSOs       = 100
	defaultGroups = 100
	maxGroups     = 500
	maxTags       = 500
)

// Caps on the length, in characters, of one piece of text. Imported QSOs can
// hold text of any length.
const (
	maxSummaryText = 200
	maxText        = 2000
)

// cutOff ends text that was cut off.
const cutOff = "... [cut off]"

// clip returns s, cut off after n characters.
func clip(s string, n int) string {
	// No string has more characters than bytes, so most need no counting.
	if len(s) <= n {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + cutOff
}

// dateLayout formats a UTC date.
const dateLayout = time.DateOnly

// isBlank reports whether s is empty but for space.
func isBlank(s string) bool { return strings.TrimSpace(s) == "" }

// qsoSummary is the short form of a QSO. It leaves out the comment and the
// other ADIF fields, which can hold an email address.
type qsoSummary struct {
	ID              int64    `json:"id" jsonschema:"pass to get_qso for everything logged"`
	Start           string   `json:"start" jsonschema:"UTC start time"`
	Call            string   `json:"call"`
	StationCallsign string   `json:"station_callsign,omitempty" jsonschema:"the user's own callsign for the QSO"`
	Band            string   `json:"band,omitempty"`
	FreqMHz         float64  `json:"freq_mhz,omitempty"`
	Mode            string   `json:"mode,omitempty" jsonschema:"the submode when there is one"`
	RSTSent         string   `json:"rst_sent,omitempty"`
	RSTRcvd         string   `json:"rst_rcvd,omitempty"`
	Name            string   `json:"name,omitempty"`
	QTH             string   `json:"qth,omitempty"`
	Grid            string   `json:"grid,omitempty"`
	DistanceKm      *float64 `json:"distance_km,omitempty"`
	Country         string   `json:"country,omitempty"`
	State           string   `json:"state,omitempty"`
	Continent       string   `json:"continent,omitempty"`
	Tags            []string `json:"tags,omitempty"`
}

// summarize returns the short form of q with tags, and text cut off after
// maxLen characters.
func summarize(q logbook.QSO, tags []string, maxLen int) qsoSummary {
	s := qsoSummary{
		ID:              q.ID,
		Start:           q.StartUTC.UTC().Format(time.RFC3339),
		Call:            q.Call,
		StationCallsign: q.StationCallsign,
		Band:            q.Band,
		FreqMHz:         mhz(q.FreqHz),
		Mode:            q.Mode,
		RSTSent:         q.RSTSent,
		RSTRcvd:         q.RSTRcvd,
		Name:            q.Name,
		QTH:             q.QTH,
		Grid:            q.Gridsquare,
		Country:         q.Country,
		State:           q.State,
		Continent:       q.Cont,
		Tags:            tags,
	}
	if q.Submode != "" {
		s.Mode = q.Submode
	}
	if q.DistanceKm.Valid {
		s.DistanceKm = &q.DistanceKm.V
	}
	for _, text := range []*string{
		&s.Call, &s.StationCallsign, &s.Band, &s.Mode, &s.RSTSent, &s.RSTRcvd,
		&s.Name, &s.QTH, &s.Grid, &s.Country, &s.State, &s.Continent,
	} {
		*text = clip(*text, maxLen)
	}
	return s
}

// mhz returns a frequency in MHz, 0 when unknown.
func mhz(hz sql.Null[int64]) float64 { return float64(hz.V) / 1e6 }

// index returns the short form of up to limit QSOs matching e from offset,
// newest first. It is never nil.
func (s *server) index(ctx context.Context, e logbook.Expr, offset, limit int) ([]qsoSummary, error) {
	qsos, err := s.log.Index(ctx, e, logbook.DefaultSort, offset, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(qsos))
	for _, q := range qsos {
		ids = append(ids, q.ID)
	}
	tags, err := s.log.TagsFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]qsoSummary, 0, len(qsos))
	for _, q := range qsos {
		out = append(out, summarize(q, tags[q.ID], maxSummaryText))
	}
	return out, nil
}

type searchInput struct {
	Pattern string `json:"pattern,omitempty" jsonschema:"which QSOs to find; leave out for every QSO"`
	Limit   int    `json:"limit,omitempty" jsonschema:"most QSOs to return: 25 unless given, and at most 100"`
	Offset  int    `json:"offset,omitempty" jsonschema:"how many matching QSOs to skip, for the next page"`
}

type searchOutput struct {
	Total      int          `json:"total" jsonschema:"how many QSOs match"`
	More       bool         `json:"more" jsonschema:"whether matching QSOs follow these"`
	NextOffset int          `json:"next_offset,omitempty" jsonschema:"offset for the next page, when more is true"`
	QSOs       []qsoSummary `json:"qsos"`
}

// searchQSOs is the search_qsos tool.
func (s *server) searchQSOs(ctx context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, searchOutput, error) {
	fail := func(err error) (*mcp.CallToolResult, searchOutput, error) { return nil, searchOutput{}, err }
	e, err := parsePattern(in.Pattern)
	if err != nil {
		return fail(err)
	}
	limit, err := pageLimit(in.Limit, defaultQSOs, maxQSOs)
	if err != nil {
		return fail(err)
	}
	if in.Offset < 0 {
		return fail(fmt.Errorf("offset %d is negative; leave it out for the first page", in.Offset))
	}
	total, err := s.log.Count(ctx, e)
	if err != nil {
		return fail(err)
	}
	qsos, err := s.index(ctx, e, in.Offset, limit)
	if err != nil {
		return fail(err)
	}
	out := searchOutput{Total: total, QSOs: qsos}
	if next := in.Offset + len(qsos); len(qsos) > 0 && next < total {
		out.More, out.NextOffset = true, next
	}
	return nil, out, nil
}

type getInput struct {
	ID int64 `json:"id" jsonschema:"the QSO's id, from search_qsos or worked_before"`
}

// confirmation is a QSO's QSL status with one service.
type confirmation struct {
	Service      string `json:"service" jsonschema:"lotw, eqsl, card or clublog"`
	Sent         string `json:"sent,omitempty" jsonschema:"Y sent, N not sent, R requested, Q queued, I ignore"`
	SentDate     string `json:"sent_date,omitempty"`
	Received     string `json:"received,omitempty" jsonschema:"Y confirmed, N not received, R requested, I ignore, V verified"`
	ReceivedDate string `json:"received_date,omitempty"`
}

// fullQSO is everything logged about a QSO.
type fullQSO struct {
	qsoSummary
	End           string            `json:"end,omitempty" jsonschema:"UTC end time"`
	ADIFMode      string            `json:"adif_mode,omitempty" jsonschema:"the ADIF mode; mode has the submode when there is one"`
	Operator      string            `json:"operator,omitempty" jsonschema:"who operated the user's station"`
	FreqRxMHz     float64           `json:"freq_rx_mhz,omitempty"`
	TxPowerWatts  float64           `json:"tx_power_watts,omitempty"`
	MyGrid        string            `json:"my_grid,omitempty"`
	DXCC          int               `json:"dxcc,omitempty" jsonschema:"DXCC entity number"`
	CQZone        int               `json:"cq_zone,omitempty"`
	ITUZone       int               `json:"itu_zone,omitempty"`
	County        string            `json:"county,omitempty"`
	Comment       string            `json:"comment,omitempty"`
	Fields        map[string]string `json:"fields,omitempty" jsonschema:"the QSO's other ADIF fields by name"`
	Confirmations []confirmation    `json:"confirmations" jsonschema:"QSL status with each service"`
}

// getQSO is the get_qso tool.
func (s *server) getQSO(ctx context.Context, _ *mcp.CallToolRequest, in getInput) (*mcp.CallToolResult, fullQSO, error) {
	q, err := s.log.Get(ctx, in.ID)
	if errors.Is(err, logbook.ErrNotFound) {
		return nil, fullQSO{}, fmt.Errorf("no QSO has id %d; use an id from search_qsos", in.ID)
	}
	if err != nil {
		return nil, fullQSO{}, err
	}
	out := fullQSO{
		qsoSummary:    summarize(q, q.Tags, maxText),
		ADIFMode:      q.Mode,
		Operator:      q.Operator,
		FreqRxMHz:     mhz(q.FreqRxHz),
		TxPowerWatts:  q.TxPwr.V,
		MyGrid:        q.MyGridsquare,
		DXCC:          q.DXCC.V,
		CQZone:        q.CQZ.V,
		ITUZone:       q.ITUZ.V,
		County:        q.Cnty,
		Comment:       clip(q.Comment, maxText),
		Fields:        make(map[string]string, len(q.Fields)),
		Confirmations: make([]confirmation, 0, len(q.Confirmations)),
	}
	if q.EndUTC.Valid {
		out.End = q.EndUTC.V.UTC().Format(time.RFC3339)
	}
	for name, v := range q.Fields {
		out.Fields[name] = clip(v, maxText)
	}
	for _, c := range q.Confirmations {
		out.Confirmations = append(out.Confirmations, confirmation{
			Service: c.Service, Sent: c.Sent, SentDate: date(c.SentDate), Received: c.Rcvd, ReceivedDate: date(c.RcvdDate),
		})
	}
	return nil, out, nil
}

// date returns t's UTC date, "" when unknown.
func date(t sql.Null[time.Time]) string {
	if !t.Valid {
		return ""
	}
	return t.V.UTC().Format(dateLayout)
}

// groupings are what log_stats can count by, in the order to list them.
var groupings = []logbook.GroupBy{
	logbook.ByBand, logbook.ByMode, logbook.ByCountry, logbook.ByContinent, logbook.ByMonth,
}

type statsInput struct {
	By      string `json:"by" jsonschema:"what to count by: band, mode, country, continent or month"`
	Pattern string `json:"pattern,omitempty" jsonschema:"which QSOs to count; leave out for every QSO"`
	Limit   int    `json:"limit,omitempty" jsonschema:"most groups to return: 100 unless given, and at most 500"`
}

type groupCount struct {
	Group string `json:"group" jsonschema:"such as 20m; (none) for QSOs where it isn't logged"`
	QSOs  int    `json:"qsos"`
}

type statsOutput struct {
	Total     int          `json:"total" jsonschema:"how many QSOs match, in every group"`
	Groups    int          `json:"groups" jsonschema:"how many groups there are"`
	Truncated bool         `json:"truncated" jsonschema:"whether counts leaves some groups out"`
	Counts    []groupCount `json:"counts"`
}

// logStats is the log_stats tool.
func (s *server) logStats(ctx context.Context, _ *mcp.CallToolRequest, in statsInput) (*mcp.CallToolResult, statsOutput, error) {
	fail := func(err error) (*mcp.CallToolResult, statsOutput, error) { return nil, statsOutput{}, err }
	by := logbook.GroupBy(strings.ToLower(strings.TrimSpace(in.By)))
	if !slices.Contains(groupings, by) {
		names := make([]string, 0, len(groupings))
		for _, g := range groupings {
			names = append(names, string(g))
		}
		return fail(fmt.Errorf("can't count by %q; use one of %s", in.By, strings.Join(names, ", ")))
	}
	e, err := parsePattern(in.Pattern)
	if err != nil {
		return fail(err)
	}
	limit, err := pageLimit(in.Limit, defaultGroups, maxGroups)
	if err != nil {
		return fail(err)
	}
	counts, err := s.log.CountBy(ctx, e, by)
	if err != nil {
		return fail(err)
	}
	out := statsOutput{Groups: len(counts), Truncated: len(counts) > limit, Counts: []groupCount{}}
	for i, c := range counts {
		out.Total += c.QSOs
		if i < limit {
			name := c.Group
			if name == "" {
				name = "(none)"
			}
			out.Counts = append(out.Counts, groupCount{Group: name, QSOs: c.QSOs})
		}
	}
	return nil, out, nil
}

type tagsInput struct{}

type tagsOutput struct {
	Total     int      `json:"total" jsonschema:"how many tags there are"`
	Truncated bool     `json:"truncated" jsonschema:"whether tags leaves some out"`
	Tags      []string `json:"tags"`
}

// listTags is the list_tags tool.
func (s *server) listTags(ctx context.Context, _ *mcp.CallToolRequest, _ tagsInput) (*mcp.CallToolResult, tagsOutput, error) {
	tags, err := s.log.Tags(ctx)
	if err != nil {
		return nil, tagsOutput{}, err
	}
	out := tagsOutput{Total: len(tags), Truncated: len(tags) > maxTags, Tags: []string{}}
	for _, t := range tags[:min(len(tags), maxTags)] {
		out.Tags = append(out.Tags, t.Name)
	}
	return nil, out, nil
}
