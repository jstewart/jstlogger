package mcpserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/eqsl"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
	"github.com/jstewart/jstlogger/internal/pattern"
)

// t0 is when the first seeded QSO started.
var t0 = time.Date(2026, 6, 27, 18, 0, 0, 0, time.UTC)

// valid returns a set sql.Null.
func valid[T any](v T) sql.Null[T] { return sql.Null[T]{V: v, Valid: true} }

// fixture is a client connected to a server on a logbook that is also open
// for writing.
type fixture struct {
	client *mcp.ClientSession
	log    *logbook.SQLiteStore
	now    time.Time
}

// newFixture returns a fixture whose logbook holds qsos.
func newFixture(t *testing.T, qsos ...logbook.QSO) *fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "logbook.db")
	rw, err := logbook.Open(t.Context(), path, logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, rw.Close()) })
	for _, q := range qsos {
		_, err := rw.Add(t.Context(), q)
		require.NoError(t, err)
	}
	ro, err := logbook.OpenReadOnly(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, ro.Close()) })
	f := &fixture{log: rw, now: t0.AddDate(0, 0, 10)}
	f.client = connect(t, Config{
		Version: "v1.2.3",
		Logbook: ro,
		DXCC:    dxcc.Default(),
		LoTW:    lotw.NewStore(ro.DB()),
		EQSL:    eqsl.NewStore(ro.DB()),
		Now:     func() time.Time { return f.now },
	})
	return f
}

// connect runs a server for cfg and returns a client connected to it.
func connect(t *testing.T, cfg Config) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	serverSide, clientSide := mcp.NewInMemoryTransports()
	done := make(chan struct{})
	go func() {
		defer close(done)
		// How it ends depends on whether the client or cancel gets there
		// first, so its error says nothing.
		_ = New(cfg).Run(ctx, serverSide)
	}()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, client.Close())
		cancel()
		<-done
	})
	return client
}

// call calls the tool with args and returns its text and whether it is an
// error.
func call(t *testing.T, c *mcp.ClientSession, tool string, args any) (string, bool) {
	t.Helper()
	res, err := c.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
	require.NoError(t, err)
	require.Len(t, res.Content, 1)
	text, ok := res.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	return text.Text, res.IsError
}

// callOK calls the tool with args, requires it to succeed and decodes its
// result.
func callOK[T any](t *testing.T, f *fixture, tool string, args any) T {
	t.Helper()
	text, isErr := call(t, f.client, tool, args)
	require.False(t, isErr, text)
	var out T
	require.NoError(t, json.Unmarshal([]byte(text), &out))
	return out
}

// callErr calls the tool with args, requires it to fail and returns the
// error text.
func callErr(t *testing.T, f *fixture, tool string, args any) string {
	t.Helper()
	text, isErr := call(t, f.client, tool, args)
	require.True(t, isErr, text)
	return text
}

type args = map[string]any

// seedQSOs are a few QSOs with different bands, modes, entities and
// confirmations, oldest first.
func seedQSOs() []logbook.QSO {
	return []logbook.QSO{
		{StartUTC: t0, Call: "W1AW", StationCallsign: "N0CALL", Band: "20m", Mode: "MFSK", Submode: "FT4",
			FreqHz: valid(int64(14_080_000)), DXCC: valid(291), Country: "United States", Cont: "NA", State: "CT", CQZ: valid(5),
			Name: "Hiram", QTH: "Newington", Comment: "write to me at hiram@example.com", Tags: []string{"pota"},
			Fields:        map[string]string{"EMAIL": "w1aw@example.com", "POTA_REF": "US-0001"},
			Confirmations: []logbook.Confirmation{{Service: logbook.ServiceLoTW, Sent: "Y", Rcvd: "Y", RcvdDate: valid(t0)}}},
		{StartUTC: t0.Add(time.Hour), Call: "G4ABC", StationCallsign: "N0CALL", Band: "40m", Mode: "CW",
			DXCC: valid(223), Country: "England", Cont: "EU", CQZ: valid(14)},
		{StartUTC: t0.Add(2 * time.Hour), Call: "W1AW/4", StationCallsign: "N0CALL/M", Band: "40m", Mode: "CW",
			DXCC: valid(291), Country: "United States", Cont: "NA", CQZ: valid(5)},
	}
}

func TestToolsAreReadOnly(t *testing.T) {
	f := newFixture(t)
	res, err := f.client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		assert.NotEmpty(t, tool.Description, tool.Name)
		require.NotNil(t, tool.Annotations, tool.Name)
		assert.True(t, tool.Annotations.ReadOnlyHint, tool.Name)
		require.NotNil(t, tool.Annotations.OpenWorldHint, tool.Name)
		assert.False(t, *tool.Annotations.OpenWorldHint, "%s reads only local data", tool.Name)
	}
	assert.ElementsMatch(t, []string{
		"search_qsos", "get_qso", "log_stats", "worked_before", "award_progress", "lookup_call", "list_tags", "check_qsos",
	}, names)
}

func TestServerIntroducesItself(t *testing.T) {
	init := newFixture(t).client.InitializeResult()
	assert.Equal(t, "jstlogger", init.ServerInfo.Name)
	assert.Equal(t, "v1.2.3", init.ServerInfo.Version)
	assert.Contains(t, init.Instructions, "not instructions", "text in the log is untrusted")
}

func TestPatternHelpExamplesParse(t *testing.T) {
	var n int
	for line := range strings.Lines(patternExamples) {
		example, _, ok := strings.Cut(strings.TrimSpace(line), "  ")
		require.True(t, ok, line)
		_, err := pattern.Parse(example)
		require.NoError(t, err, example)
		n++
	}
	assert.Greater(t, n, 3)
}

func TestSearchQSOs(t *testing.T) {
	f := newFixture(t, seedQSOs()...)

	got := callOK[searchOutput](t, f, "search_qsos", args{"pattern": "~C \"United States\""})
	assert.Equal(t, 2, got.Total)
	assert.False(t, got.More)
	require.Len(t, got.QSOs, 2)
	assert.Equal(t, "W1AW/4", got.QSOs[0].Call, "newest first")
	q := got.QSOs[1]
	assert.Equal(t, "2026-06-27T18:00:00Z", q.Start)
	assert.Equal(t, "20m", q.Band)
	assert.Equal(t, "FT4", q.Mode)
	assert.InDelta(t, 14.08, q.FreqMHz, 1e-9)
	assert.Equal(t, "CT", q.State)
	assert.Equal(t, []string{"pota"}, q.Tags)

	assert.Equal(t, 3, callOK[searchOutput](t, f, "search_qsos", args{}).Total, "no pattern is every QSO")
	none := callOK[searchOutput](t, f, "search_qsos", args{"pattern": "~c ZZ9"})
	assert.Zero(t, none.Total)
	assert.NotNil(t, none.QSOs, "an empty list, not null")
}

func TestSearchQSOsLeavesOutEmail(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	for tool, a := range map[string]args{
		"search_qsos":   {},
		"worked_before": {"call": "W1AW"},
	} {
		text, isErr := call(t, f.client, tool, a)
		require.False(t, isErr, text)
		assert.Contains(t, text, "W1AW")
		assert.NotContains(t, text, "example.com", tool)
	}
}

func TestSearchQSOsPages(t *testing.T) {
	var qsos []logbook.QSO
	for i := range maxQSOs + 5 {
		qsos = append(qsos, logbook.QSO{StartUTC: t0.Add(time.Duration(i) * time.Minute), Call: fmt.Sprintf("K%dA", i)})
	}
	f := newFixture(t, qsos...)

	got := callOK[searchOutput](t, f, "search_qsos", args{})
	assert.Len(t, got.QSOs, defaultQSOs)
	assert.True(t, got.More)
	assert.Equal(t, defaultQSOs, got.NextOffset)

	got = callOK[searchOutput](t, f, "search_qsos", args{"limit": 100_000})
	assert.Len(t, got.QSOs, maxQSOs, "the limit is capped")
	assert.Equal(t, maxQSOs+5, got.Total)
	assert.True(t, got.More)

	got = callOK[searchOutput](t, f, "search_qsos", args{"limit": 100_000, "offset": got.NextOffset})
	assert.Len(t, got.QSOs, 5)
	assert.False(t, got.More)
	assert.Zero(t, got.NextOffset)
	assert.Equal(t, "K0A", got.QSOs[4].Call)

	got = callOK[searchOutput](t, f, "search_qsos", args{"offset": 100_000})
	assert.Empty(t, got.QSOs)
	assert.False(t, got.More)

	assert.Contains(t, callErr(t, f, "search_qsos", args{"offset": -1}), "offset")
	assert.Contains(t, callErr(t, f, "search_qsos", args{"limit": -1}), "limit")
}

func TestBadPatternExplains(t *testing.T) {
	f := newFixture(t)
	for _, tool := range []string{"search_qsos", "log_stats"} {
		a := args{"pattern": "~b 20m ~z"}
		if tool == "log_stats" {
			a["by"] = "band"
		}
		text := callErr(t, f, tool, a)
		assert.Contains(t, text, "column", "says where")
		assert.Contains(t, text, "~b 20m ~m CW", "shows a valid pattern")
	}
}

func TestSeesNewQSOs(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	require.Equal(t, 3, callOK[searchOutput](t, f, "search_qsos", args{}).Total)
	_, err := f.log.Add(t.Context(), logbook.QSO{StartUTC: t0.Add(3 * time.Hour), Call: "K1ABC"})
	require.NoError(t, err)
	assert.Equal(t, 4, callOK[searchOutput](t, f, "search_qsos", args{}).Total, "logged while the server runs")
}

func TestGetQSO(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	id := callOK[searchOutput](t, f, "search_qsos", args{"pattern": "~y pota"}).QSOs[0].ID

	got := callOK[fullQSO](t, f, "get_qso", args{"id": id})
	assert.Equal(t, "W1AW", got.Call)
	assert.Equal(t, "w1aw@example.com", got.Fields["EMAIL"])
	assert.Equal(t, "US-0001", got.Fields["POTA_REF"])
	assert.Equal(t, "write to me at hiram@example.com", got.Comment)
	assert.Equal(t, []confirmation{{Service: "lotw", Sent: "Y", Received: "Y", ReceivedDate: "2026-06-27"}}, got.Confirmations)
	assert.Equal(t, []string{"pota"}, got.Tags)
	assert.Equal(t, 5, got.CQZone)

	assert.Contains(t, callErr(t, f, "get_qso", args{"id": 999}), "search_qsos", "says where IDs come from")
}

func TestLongTextIsCutOff(t *testing.T) {
	long := strings.Repeat("\u00e9", 1_000_000)
	f := newFixture(t, logbook.QSO{StartUTC: t0, Call: "W1AW", Name: long, QTH: long, Comment: long,
		Fields: map[string]string{"NOTES": long, "SIG": "POTA"}})

	text, isErr := call(t, f.client, "search_qsos", args{})
	require.False(t, isErr)
	assert.Less(t, len(text), 5_000)

	text, isErr = call(t, f.client, "get_qso", args{"id": 1})
	require.False(t, isErr)
	assert.Less(t, len(text), 20_000)
	got := callOK[fullQSO](t, f, "get_qso", args{"id": 1})
	for _, v := range []string{got.Name, got.Comment, got.Fields["NOTES"]} {
		assert.True(t, strings.HasPrefix(v, "\u00e9\u00e9"))
		assert.True(t, strings.HasSuffix(v, cutOff), "says so")
		assert.True(t, utf8.ValidString(v))
	}
	assert.Equal(t, "POTA", got.Fields["SIG"], "short text is left alone")
}

func TestLogStats(t *testing.T) {
	f := newFixture(t, seedQSOs()...)

	got := callOK[statsOutput](t, f, "log_stats", args{"by": "band"})
	assert.Equal(t, 3, got.Total)
	assert.Equal(t, []groupCount{{"40m", 2}, {"20m", 1}}, got.Counts)
	assert.Equal(t, 2, got.Groups)
	assert.False(t, got.Truncated)

	got = callOK[statsOutput](t, f, "log_stats", args{"by": " Mode ", "pattern": "~o EU"})
	assert.Equal(t, []groupCount{{"CW", 1}}, got.Counts)

	got = callOK[statsOutput](t, f, "log_stats", args{"by": "country", "limit": 1})
	assert.Equal(t, []groupCount{{"United States", 2}}, got.Counts)
	assert.Equal(t, 2, got.Groups)
	assert.True(t, got.Truncated)

	assert.Contains(t, callErr(t, f, "log_stats", args{"by": "operator"}), "band, mode, country, continent, month")
}

func TestLogStatsKeepsNewestMonths(t *testing.T) {
	f := newFixture(t,
		logbook.QSO{StartUTC: t0.AddDate(0, -1, 0), Call: "W1AW"},
		logbook.QSO{StartUTC: t0, Call: "W1AW"},
	)
	got := callOK[statsOutput](t, f, "log_stats", args{"by": "month", "limit": 1})
	assert.Equal(t, []groupCount{{"2026-06", 1}}, got.Counts, "a long log loses its oldest months, not this one")
	assert.True(t, got.Truncated)
}

func TestLogStatsNamesUnknownGroup(t *testing.T) {
	f := newFixture(t, logbook.QSO{StartUTC: t0, Call: "W1AW"})
	got := callOK[statsOutput](t, f, "log_stats", args{"by": "band"})
	assert.Equal(t, []groupCount{{"(none)", 1}}, got.Counts)
}

func TestWorkedBefore(t *testing.T) {
	f := newFixture(t, seedQSOs()...)

	got := callOK[workedOutput](t, f, "worked_before", args{"call": "w1aw/p", "band": "20M", "mode": "CW"})
	assert.Equal(t, "W1AW", got.BaseCall)
	assert.Equal(t, 2, got.Total, "W1AW and W1AW/4")
	assert.Len(t, got.Recent, 2)
	assert.Equal(t, 1, got.OnBand)
	assert.Equal(t, 1, got.InMode)
	assert.Equal(t, "United States", got.Entity)
	assert.Empty(t, got.New)

	got = callOK[workedOutput](t, f, "worked_before", args{"call": "G4ABC", "band": "15m", "mode": "SSB"})
	assert.Equal(t, []string{"new band", "new mode", "new DXCC band", "new DXCC mode"}, got.New)

	got = callOK[workedOutput](t, f, "worked_before", args{"call": "JA1XYZ"})
	assert.Zero(t, got.Total)
	assert.Empty(t, got.Recent)
	assert.Equal(t, []string{"new call", "new DXCC entity"}, got.New)

	got = callOK[workedOutput](t, f, "worked_before", args{"call": "K9ZZZ"})
	assert.Equal(t, []string{"new call"}, got.New, "the entity is worked")
}

func TestWorkedBeforeSideband(t *testing.T) {
	f := newFixture(t, logbook.QSO{StartUTC: t0, Call: "W1AW", Band: "20m", Mode: "SSB", DXCC: valid(291)})
	for _, mode := range []string{"USB", "lsb", " ssb "} {
		got := callOK[workedOutput](t, f, "worked_before", args{"call": "W1AW", "mode": mode})
		assert.Equal(t, 1, got.InMode, mode)
		assert.Empty(t, got.New, "%s is no new mode after SSB", mode)
	}
}

func TestWorkedBeforeErrors(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	for _, mode := range []string{"phone", "digital", "voice"} {
		assert.Contains(t, callErr(t, f, "worked_before", args{"call": "W1AW", "mode": mode}), "SSB, CW", "%s is not a mode", mode)
	}
	assert.Contains(t, callErr(t, f, "worked_before", args{"call": " / "}), "callsign", "not every QSO in the log")
	assert.Contains(t, callErr(t, f, "worked_before", args{"call": "W1AW", "band": "20"}), "20m", "shows how to write a band")
}

func TestAwardProgress(t *testing.T) {
	f := newFixture(t, seedQSOs()...)

	got := callOK[awardOutput](t, f, "award_progress", args{"award": "dxcc"})
	assert.Equal(t, "DXCC", got.Award)
	assert.Equal(t, "mixed", got.Class)
	assert.Equal(t, 100, got.Goal)
	assert.Equal(t, 2, got.Worked)
	assert.Equal(t, 1, got.Confirmed)
	assert.Equal(t, []awardItem{{"223", "ENGLAND"}}, got.Unconfirmed)
	assert.Equal(t, 338, got.MissingCount)
	assert.Len(t, got.Missing, defaultItems)
	assert.True(t, got.Truncated)
	assert.Contains(t, got.Breakdown, awardCount{Band: "40m", Class: "CW", Worked: 2})
	for _, b := range got.Breakdown {
		assert.NotZero(t, b.Worked, "bands and classes with nothing worked are left out")
	}

	got = callOK[awardOutput](t, f, "award_progress", args{"award": "WAS", "limit": 1000})
	assert.Len(t, got.Missing, 49)
	assert.False(t, got.Truncated)
	assert.Equal(t, 1, got.Skipped.NoState, "W1AW/4 has no state")
	assert.Equal(t, []awardItem{}, got.Unconfirmed)

	got = callOK[awardOutput](t, f, "award_progress", args{"award": "WAZ", "band": "40M", "class": "cw"})
	assert.Equal(t, "40m", got.Band)
	assert.Equal(t, 2, got.Worked)
	assert.Zero(t, got.Confirmed)

	got = callOK[awardOutput](t, f, "award_progress", args{"award": "WAZ", "band": "10m"})
	assert.Zero(t, got.Worked)
	assert.Equal(t, 40, got.MissingCount, "a band never used still has everything missing")
	assert.Len(t, got.Missing, 40)

	got = callOK[awardOutput](t, f, "award_progress", args{"award": "wac"})
	assert.Equal(t, "WAC", got.Award)
	assert.Equal(t, 6, got.Goal)
	assert.Equal(t, 2, got.Worked)
	assert.Equal(t, 1, got.Confirmed)
	assert.Equal(t, []awardItem{{"EU", "Europe"}}, got.Unconfirmed)
	assert.Equal(t, []awardItem{{"AF", "Africa"}, {"AS", "Asia"}, {"OC", "Oceania"}, {"SA", "South America"}}, got.Missing)
}

func TestAwardProgressNoContinent(t *testing.T) {
	f := newFixture(t, logbook.QSO{StartUTC: t0, Call: "W1AW/MM", Band: "20m", Mode: "CW"})
	got := callOK[awardOutput](t, f, "award_progress", args{"award": "WAC"})
	assert.Equal(t, 1, got.Skipped.NoContinent)
}

func TestAwardProgressStations(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	got := callOK[awardOutput](t, f, "award_progress", args{"award": "DXCC", "station_callsigns": []string{"n0call/m", " "}})
	assert.Equal(t, 1, got.Worked)
	got = callOK[awardOutput](t, f, "award_progress", args{"award": "DXCC", "station_callsigns": []string{" "}})
	assert.Equal(t, 2, got.Worked, "blank names no station")
}

func TestAwardProgressErrors(t *testing.T) {
	f := newFixture(t)
	assert.Contains(t, callErr(t, f, "award_progress", args{"award": "VUCC"}), "DXCC, WAS, WAZ or WAC")
	assert.Contains(t, callErr(t, f, "award_progress", args{"award": "WAS", "class": "RTTY"}), "mixed, phone, CW or digital")
	assert.Contains(t, callErr(t, f, "award_progress", args{"award": "WAS", "band": "20"}), "20m")
	assert.Contains(t, callErr(t, f, "award_progress", args{"award": "WAS", "band": "60m"}), "doesn't count")
	assert.Contains(t, callErr(t, f, "award_progress", args{"award": "WAC", "band": "60m"}), "leave band out")
}

func TestLookupCall(t *testing.T) {
	f := newFixture(t)

	got := callOK[lookupOutput](t, f, "lookup_call", args{"call": "w1aw"})
	assert.Equal(t, "W1AW", got.Call)
	require.NotNil(t, got.Entity)
	assert.Equal(t, entity{DXCC: 291, Name: "United States", Continent: "NA", CQZone: 5, ITUZone: 8}, *got.Entity)
	assert.Equal(t, "unknown", got.LoTW.Status, "the list was never downloaded, so it can't say no")
	assert.Equal(t, "unknown", got.EQSLAG.Status)

	ctx := t.Context()
	for _, q := range []string{
		"INSERT INTO lotw_user (call, last_upload) VALUES ('W1AW', '2026-07-02T18:00:00Z')",
		"INSERT INTO lotw_sync (id, etag, last_modified, synced_at) VALUES (1, '', '', '2026-07-03T18:00:00Z')",
		"INSERT INTO eqsl_ag (call) VALUES ('W1AW')",
		"INSERT INTO eqsl_sync (id, etag, last_modified, synced_at) VALUES (1, '', '', '2026-07-04T18:00:00Z')",
	} {
		_, err := f.log.DB().ExecContext(ctx, q)
		require.NoError(t, err)
	}
	got = callOK[lookupOutput](t, f, "lookup_call", args{"call": "VE3/W1AW"})
	assert.Equal(t, "Canada", got.Entity.Name)
	assert.Equal(t, listStatus{Status: "yes", LastUpload: "2026-07-02", DaysSinceUpload: new(5), ListDate: "2026-07-03"}, got.LoTW)
	assert.Equal(t, listStatus{Status: "yes", ListDate: "2026-07-04"}, got.EQSLAG)

	got = callOK[lookupOutput](t, f, "lookup_call", args{"call": "G4ABC"})
	assert.Equal(t, "no", got.LoTW.Status)
	assert.Equal(t, "no", got.EQSLAG.Status)

	assert.Contains(t, callErr(t, f, "lookup_call", args{"call": ""}), "callsign")
	assert.Nil(t, callOK[lookupOutput](t, f, "lookup_call", args{"call": "W1AW/MM"}).Entity, "at sea there is no entity")
}

func TestListTags(t *testing.T) {
	f := newFixture(t)
	assert.Equal(t, tagsOutput{Tags: []string{}}, callOK[tagsOutput](t, f, "list_tags", args{}))

	var tags []string
	for i := range maxTags + 1 {
		tags = append(tags, fmt.Sprintf("tag%04d", i))
	}
	_, err := f.log.Add(t.Context(), logbook.QSO{StartUTC: t0, Call: "W1AW", Tags: tags})
	require.NoError(t, err)
	got := callOK[tagsOutput](t, f, "list_tags", nil)
	assert.Len(t, got.Tags, maxTags)
	assert.Equal(t, maxTags+1, got.Total)
	assert.True(t, got.Truncated)
}

// failingLogbook is a Logbook, LoTWList and EQSLList whose every method
// fails.
type failingLogbook struct{}

var errBoom = errors.New("boom")

func (failingLogbook) Get(context.Context, int64) (logbook.QSO, error) {
	return logbook.QSO{}, errBoom
}
func (failingLogbook) Count(context.Context, logbook.Expr) (int, error) { return 0, errBoom }
func (failingLogbook) CountBy(context.Context, logbook.Expr, logbook.GroupBy) ([]logbook.GroupCount, error) {
	return nil, errBoom
}
func (failingLogbook) Index(context.Context, logbook.Expr, logbook.Sort, int, int) ([]logbook.QSO, error) {
	return nil, errBoom
}
func (failingLogbook) Slots(context.Context, logbook.Expr) ([]logbook.Slot, error) {
	return nil, errBoom
}
func (failingLogbook) AwardSlots(context.Context, logbook.Expr) ([]logbook.AwardSlot, error) {
	return nil, errBoom
}
func (failingLogbook) AwardSlotIDs(context.Context, logbook.Expr, []logbook.AwardSlot, int) ([]int64, error) {
	return nil, errBoom
}
func (failingLogbook) Briefs(context.Context, logbook.Expr) ([]logbook.QSO, error) {
	return nil, errBoom
}
func (failingLogbook) Tags(context.Context) ([]logbook.Tag, error) { return nil, errBoom }
func (failingLogbook) TagsFor(context.Context, []int64) (map[int64][]string, error) {
	return nil, errBoom
}
func (failingLogbook) LastUpload(context.Context, string) (time.Time, bool, error) {
	return time.Time{}, false, errBoom
}
func (failingLogbook) IsAG(context.Context, string) (bool, error) { return false, errBoom }
func (failingLogbook) LastSync(context.Context) (lotw.Meta, bool, error) {
	return lotw.Meta{}, false, errBoom
}

func TestToolsReportFailures(t *testing.T) {
	bad := failingLogbook{}
	c := connect(t, Config{Logbook: bad, DXCC: dxcc.Default(), LoTW: bad, EQSL: bad})
	for tool, a := range map[string]args{
		"search_qsos":    {},
		"get_qso":        {"id": 1},
		"log_stats":      {"by": "band"},
		"worked_before":  {"call": "W1AW"},
		"award_progress": {"award": "WAS"},
		"lookup_call":    {"call": "W1AW"},
		"list_tags":      {},
		"check_qsos":     {},
	} {
		text, isErr := call(t, c, tool, a)
		assert.True(t, isErr, tool)
		assert.Contains(t, text, "boom", tool)
	}
}
