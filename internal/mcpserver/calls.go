package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jstewart/jstlogger/internal/adif"
	"github.com/jstewart/jstlogger/internal/awards"
	"github.com/jstewart/jstlogger/internal/callsign"
	"github.com/jstewart/jstlogger/internal/feed"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
)

// recentWorked is how many earlier QSOs worked_before returns.
const recentWorked = 10

// parseCall returns call as callsigns are stored, or an error when it holds
// no callsign.
func parseCall(call string) (string, error) {
	if callsign.Base(call) == "" {
		return "", fmt.Errorf("%q is not a callsign; give one such as W1AW or VE3/W1AW", call)
	}
	return callsign.Normalize(call), nil
}

// parseBand returns band as it is stored, "" when it is blank, or an error
// when there is no such band.
func parseBand(band string) (string, error) {
	band = strings.ToLower(strings.TrimSpace(band))
	if band != "" && !logbook.IsBand(band) {
		return "", fmt.Errorf("%q is not a band; write it as a wavelength such as 20m or 70cm", band)
	}
	return band, nil
}

// parseMode returns the mode to look for when a new QSO is in mode, "" when it
// is blank, or an error when there is no such mode. Sidebands are SSB, as most
// programs log them, so USB after SSB is no new mode.
func parseMode(mode string) (string, error) {
	mode = strings.ToUpper(strings.TrimSpace(mode))
	if mode == "" {
		return "", nil
	}
	switch adif.ModeOf(mode) {
	case "":
		return "", fmt.Errorf("%q is not an ADIF mode; use one such as SSB, CW, FT8 or RTTY", mode)
	case "SSB":
		return "SSB", nil
	}
	return mode, nil
}

type workedInput struct {
	Call string `json:"call" jsonschema:"the station's callsign"`
	Band string `json:"band,omitempty" jsonschema:"band for the new QSO, such as 20m"`
	Mode string `json:"mode,omitempty" jsonschema:"mode or submode for the new QSO, such as CW, SSB or FT8"`
}

type workedOutput struct {
	BaseCall string       `json:"base_call" jsonschema:"the call without portable prefixes and suffixes"`
	Total    int          `json:"total" jsonschema:"earlier QSOs with the station"`
	OnBand   int          `json:"on_band" jsonschema:"of those, how many on the given band"`
	InMode   int          `json:"in_mode" jsonschema:"of those, how many in the given mode"`
	Entity   string       `json:"entity,omitempty" jsonschema:"the station's DXCC entity"`
	New      []string     `json:"new" jsonschema:"what a QSO now would be: new call, new band, new mode, new DXCC entity, new DXCC band, or new DXCC mode (first phone, CW or digital QSO with the entity); empty when nothing is new"`
	Recent   []qsoSummary `json:"recent" jsonschema:"the newest earlier QSOs, up to 10"`
}

// workedBefore is the worked_before tool.
func (s *server) workedBefore(ctx context.Context, _ *mcp.CallToolRequest, in workedInput) (*mcp.CallToolResult, workedOutput, error) {
	fail := func(err error) (*mcp.CallToolResult, workedOutput, error) { return nil, workedOutput{}, err }
	call, err := parseCall(in.Call)
	if err != nil {
		return fail(err)
	}
	band, err := parseBand(in.Band)
	if err != nil {
		return fail(err)
	}
	mode, err := parseMode(in.Mode)
	if err != nil {
		return fail(err)
	}

	out := workedOutput{BaseCall: callsign.Base(call), New: []string{}}
	withCall := logbook.CallBaseIs{Call: call}
	if out.Total, err = s.log.Count(ctx, withCall); err != nil {
		return fail(err)
	}
	if out.Recent, err = s.index(ctx, withCall, 0, recentWorked); err != nil {
		return fail(err)
	}
	if band != "" {
		if out.OnBand, err = s.log.Count(ctx, logbook.And{withCall, logbook.Filter{Bands: []string{band}}}); err != nil {
			return fail(err)
		}
	}
	if mode != "" {
		if out.InMode, err = s.log.Count(ctx, logbook.And{withCall, logbook.ModeIs{Mode: mode}}); err != nil {
			return fail(err)
		}
	}
	add := func(isNew bool, what string) {
		if isNew {
			out.New = append(out.New, what)
		}
	}
	add(out.Total == 0, "new call")
	add(out.Total != 0 && band != "" && out.OnBand == 0, "new band")
	add(out.Total != 0 && mode != "" && out.InMode == 0, "new mode")

	if ent, ok := s.dxcc.Lookup(call); ok {
		out.Entity = ent.Name
		alert, err := awards.CheckDXCC(ctx, s.log, ent.DXCC, band, mode, 0)
		if err != nil {
			return fail(err)
		}
		add(alert.NewEntity, "new DXCC entity")
		add(alert.NewBand, "new DXCC band")
		add(alert.NewMode, "new DXCC mode")
	}
	return nil, out, nil
}

type lookupInput struct {
	Call string `json:"call" jsonschema:"the callsign to look up"`
}

type entity struct {
	DXCC      int    `json:"dxcc" jsonschema:"DXCC entity number"`
	Name      string `json:"name"`
	Continent string `json:"continent"`
	CQZone    int    `json:"cq_zone"`
	ITUZone   int    `json:"itu_zone"`
}

// Statuses of a call on a downloaded list.
const (
	listed   = "yes"
	unlisted = "no"
	// noList means the list was never downloaded.
	noList = "unknown"
)

// listStatus tells whether a call is on a downloaded list.
type listStatus struct {
	Status          string `json:"status" jsonschema:"yes, no, or unknown when the list was never downloaded"`
	LastUpload      string `json:"last_upload,omitempty" jsonschema:"UTC date of the station's last LoTW upload"`
	DaysSinceUpload *int   `json:"days_since_upload,omitempty"`
	ListDate        string `json:"list_date,omitempty" jsonschema:"UTC date jstlogger last downloaded the list"`
}

type lookupOutput struct {
	Call   string     `json:"call"`
	Entity *entity    `json:"entity,omitempty" jsonschema:"left out when the call is in no known entity, such as at sea"`
	LoTW   listStatus `json:"lotw" jsonschema:"whether the station uses LoTW"`
	EQSLAG listStatus `json:"eqsl_ag" jsonschema:"whether the station is an eQSL Authenticity Guaranteed member"`
}

// lookupCall is the lookup_call tool.
func (s *server) lookupCall(ctx context.Context, _ *mcp.CallToolRequest, in lookupInput) (*mcp.CallToolResult, lookupOutput, error) {
	fail := func(err error) (*mcp.CallToolResult, lookupOutput, error) { return nil, lookupOutput{}, err }
	call, err := parseCall(in.Call)
	if err != nil {
		return fail(err)
	}
	out := lookupOutput{Call: call}
	if e, ok := s.dxcc.Lookup(call); ok {
		out.Entity = &entity{DXCC: e.DXCC, Name: e.Name, Continent: e.Continent, CQZone: e.CQZone, ITUZone: e.ITUZone}
	}
	last, user, err := s.lotw.LastUpload(ctx, call)
	if err != nil {
		return fail(err)
	}
	if out.LoTW, err = status(ctx, s.lotw.LastSync, user); err != nil {
		return fail(err)
	}
	if user {
		days := lotw.DaysAgo(last, s.now())
		out.LoTW.LastUpload, out.LoTW.DaysSinceUpload = last.UTC().Format(dateLayout), &days
	}
	member, err := s.eqsl.IsAG(ctx, call)
	if err != nil {
		return fail(err)
	}
	if out.EQSLAG, err = status(ctx, s.eqsl.LastSync, member); err != nil {
		return fail(err)
	}
	return nil, out, nil
}

// status returns the status of a call that is on a list or not, given the
// list's last sync.
func status(ctx context.Context, lastSync func(context.Context) (feed.Meta, bool, error), onList bool) (listStatus, error) {
	meta, synced, err := lastSync(ctx)
	if err != nil {
		return listStatus{}, err
	}
	var st listStatus
	switch {
	case onList:
		st.Status = listed
	case synced:
		st.Status = unlisted
	default:
		st.Status = noList
	}
	if synced {
		st.ListDate = meta.SyncedAt.UTC().Format(time.DateOnly)
	}
	return st, nil
}
