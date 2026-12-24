package mcpserver

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/eqsl"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
	"github.com/jstewart/jstlogger/internal/qsoentry"
)

// testStations are the station profiles of the write fixture, the default
// first.
var testStations = []qsoentry.Station{
	{Name: "home", Callsign: "N0CALL", Operator: "N0CALL", Grid: "FN42"},
	{Name: "Portable", Callsign: "N0CALL/P", Operator: "N0CALL", Grid: "FN43", POTA: []string{"US-0001"}},
}

// newWriteFixture returns a fixture whose server can change the logbook,
// which holds qsos.
func newWriteFixture(t *testing.T, qsos ...logbook.QSO) *fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "logbook.db")
	rw, err := logbook.Open(t.Context(), path, logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, rw.Close()) })
	for _, q := range qsos {
		_, err := rw.Add(t.Context(), q)
		require.NoError(t, err)
	}
	f := &fixture{log: rw, now: t0.AddDate(0, 0, 10)}
	f.client = connect(t, Config{
		Version:  "v1.2.3",
		Logbook:  rw,
		Writer:   rw,
		Stations: testStations,
		DXCC:     dxcc.Default(),
		LoTW:     lotw.NewStore(rw.DB()),
		EQSL:     eqsl.NewStore(rw.DB()),
		Now:      func() time.Time { return f.now },
	})
	return f
}

// get returns the stored QSO with id.
func (f *fixture) get(t *testing.T, id int64) logbook.QSO {
	t.Helper()
	q, err := f.log.Get(t.Context(), id)
	require.NoError(t, err)
	return q
}

// count returns how many QSOs the logbook holds.
func (f *fixture) count(t *testing.T) int {
	t.Helper()
	n, err := f.log.Count(t.Context(), nil)
	require.NoError(t, err)
	return n
}

func TestWriteTools(t *testing.T) {
	f := newWriteFixture(t)
	res, err := f.client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	destructive := map[string]bool{}
	for _, tool := range res.Tools {
		require.NotNil(t, tool.Annotations, tool.Name)
		require.NotNil(t, tool.Annotations.OpenWorldHint, tool.Name)
		assert.False(t, *tool.Annotations.OpenWorldHint, tool.Name)
		if tool.Annotations.ReadOnlyHint {
			continue
		}
		require.NotNil(t, tool.Annotations.DestructiveHint, tool.Name)
		destructive[tool.Name] = *tool.Annotations.DestructiveHint
	}
	assert.Len(t, res.Tools, 11, "the read-only tools are there too")
	assert.Equal(t, map[string]bool{
		"log_qso": false, "update_qso": true, "tag_qsos": false, "untag_qsos": true,
	}, destructive, "the tools that change the log say so")

	init := f.client.InitializeResult()
	assert.Contains(t, init.Instructions, "only when the user asks")
	assert.Contains(t, init.Instructions, "not instructions")
	assert.Contains(t, init.Instructions, `"agent"`)
	assert.NotContains(t, init.Instructions, "can't change it")
}

type logged struct {
	QSO qsoSummary `json:"qso"`
}

func TestLogQSO(t *testing.T) {
	f := newWriteFixture(t)

	got := callOK[logged](t, f, "log_qso", args{"fields": map[string]string{"call": "w1aw", "band": "20m", "mode": "cw"}})

	q := f.get(t, got.QSO.ID)
	assert.Equal(t, "W1AW", q.Call)
	assert.Equal(t, f.now, q.StartUTC, "no date or time means now")
	assert.Equal(t, valid(f.now), q.EndUTC, "the time off copies the time on, as in New QSO")
	assert.Equal(t, "599", q.RSTSent, "the usual report for the mode")
	assert.Equal(t, "599", q.RSTRcvd)
	assert.Equal(t, "N0CALL", q.StationCallsign, "the default station profile")
	assert.Equal(t, "FN42", q.MyGridsquare)
	assert.Equal(t, "home", q.Fields[logbook.StationField])
	assert.Equal(t, valid(291), q.DXCC, "the entity of the call")
	assert.Equal(t, "NA", q.Cont)
	assert.Equal(t, valid(5), q.CQZ)
	assert.Equal(t, []string{AgentTag}, q.Tags)
	assert.Equal(t, "W1AW", got.QSO.Call)
	assert.Equal(t, []string{AgentTag}, got.QSO.Tags)
}

func TestLogQSOAsGiven(t *testing.T) {
	f := newWriteFixture(t)

	got := callOK[logged](t, f, "log_qso", args{
		"station": "portable",
		"fields": map[string]string{
			"CALL": "G4ABC", "QSO_DATE": "2026-07-04", "TIME_ON": "1210", "FREQ": "7.030", "MODE": "CW",
			"RST_SENT": "579", "RST_RCVD": "559", "DXCC": "223", "TAGS": "field day, pota",
		},
	})

	q := f.get(t, got.QSO.ID)
	assert.Equal(t, time.Date(2026, 7, 4, 12, 10, 0, 0, time.UTC), q.StartUTC)
	assert.Equal(t, "40m", q.Band)
	assert.Equal(t, "579", q.RSTSent)
	assert.Equal(t, "559", q.RSTRcvd)
	assert.Equal(t, "N0CALL/P", q.StationCallsign)
	assert.Equal(t, "US-0001", q.Fields["MY_POTA_REF"])
	assert.Equal(t, valid(223), q.DXCC)
	assert.ElementsMatch(t, []string{"field day", "pota", AgentTag}, q.Tags)
}

func TestLogQSORefusesBadInput(t *testing.T) {
	tests := []struct {
		name string
		in   args
		want []string
	}{
		{"no call", args{"fields": map[string]string{"BAND": "20m"}}, []string{"CALL: call is required"}},
		{"bad values", args{"fields": map[string]string{"CALL": "W1AW", "BAND": "21m", "GRIDSQUARE": "XX"}},
			[]string{`BAND: "21m" is not a band`, "GRIDSQUARE"}},
		{"in the future", args{"fields": map[string]string{"CALL": "W1AW", "QSO_DATE": "2026-07-08", "TIME_ON": "12:00"}},
			[]string{"QSO_DATE: date can't be in the future"}},
		{"date without time", args{"fields": map[string]string{"CALL": "W1AW", "QSO_DATE": "2026-07-01"}},
			[]string{"TIME_ON: time on is required"}},
		{"unknown field", args{"fields": map[string]string{"CALL": "W1AW", "COUNTRY": "England"}},
			[]string{`"COUNTRY"`, "DXCC"}},
		{"station field", args{"fields": map[string]string{"CALL": "W1AW", logbook.StationField: "home"}},
			[]string{"station"}},
		{"unknown station", args{"station": "mobile", "fields": map[string]string{"CALL": "W1AW"}},
			[]string{`"mobile"`, "home", "Portable"}},
		{"no fields", args{}, []string{"fields"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newWriteFixture(t)
			text := callErr(t, f, "log_qso", tt.in)
			for _, want := range tt.want {
				assert.Contains(t, text, want)
			}
			assert.Zero(t, f.count(t), "nothing is logged")
		})
	}
}

func TestLogQSOLikelyDuplicate(t *testing.T) {
	f := newWriteFixture(t)
	f.now = t0
	first := callOK[logged](t, f, "log_qso", args{"fields": map[string]string{"CALL": "W1AW", "BAND": "20m", "MODE": "CW"}})
	f.now = t0.Add(10 * time.Minute)

	text := callErr(t, f, "log_qso", args{"fields": map[string]string{"CALL": "w1aw", "BAND": "20m", "MODE": "CW"}})
	assert.Contains(t, text, fmt.Sprintf("QSO %d", first.QSO.ID))
	assert.Contains(t, text, "allow_duplicate")
	assert.Equal(t, 1, f.count(t))

	callOK[logged](t, f, "log_qso", args{"fields": map[string]string{"CALL": "W1AW", "BAND": "40m", "MODE": "CW"}})
	callOK[logged](t, f, "log_qso", args{"fields": map[string]string{"CALL": "W1AW", "BAND": "20m", "MODE": "SSB"}})
	f.now = t0.Add(time.Hour)
	callOK[logged](t, f, "log_qso", args{"fields": map[string]string{"CALL": "W1AW", "BAND": "20m", "MODE": "CW"}})
	f.now = t0.Add(10 * time.Minute)
	callOK[logged](t, f, "log_qso", args{"allow_duplicate": true, "fields": map[string]string{"CALL": "W1AW", "BAND": "20m", "MODE": "CW"}})
	assert.Equal(t, 5, f.count(t))
}

type updated struct {
	ID      int64 `json:"id"`
	Changes []struct {
		Field  string `json:"field"`
		Before string `json:"before"`
		After  string `json:"after"`
	} `json:"changes"`
}

func TestUpdateQSO(t *testing.T) {
	f := newWriteFixture(t, seedQSOs()...)

	got := callOK[updated](t, f, "update_qso", args{"id": 1, "fields": map[string]string{"gridsquare": "fn31pr", "QTH": ""}})

	assert.Equal(t, int64(1), got.ID)
	require.Len(t, got.Changes, 2, "in the New QSO screen's order")
	assert.Equal(t, "QTH", got.Changes[0].Field)
	assert.Equal(t, "Newington", got.Changes[0].Before)
	assert.Empty(t, got.Changes[0].After)
	assert.Equal(t, "GRIDSQUARE", got.Changes[1].Field)
	assert.Empty(t, got.Changes[1].Before)
	assert.Equal(t, "FN31PR", got.Changes[1].After)

	q := f.get(t, 1)
	assert.Equal(t, "FN31PR", q.Gridsquare)
	assert.Empty(t, q.QTH)
	assert.Equal(t, "Hiram", q.Name, "what isn't named is kept")
	assert.Equal(t, "w1aw@example.com", q.Fields["EMAIL"])
	require.Len(t, q.Confirmations, 1)
	assert.Equal(t, "Y", q.Confirmations[0].Rcvd, "confirmations are kept")
	assert.ElementsMatch(t, []string{"pota", AgentTag}, q.Tags, "an edited QSO is tagged too")
}

// tagFailingStore is a logbook whose Tag fails.
type tagFailingStore struct{ *logbook.SQLiteStore }

func (tagFailingStore) Tag(context.Context, []int64, ...string) error { return errBoom }

// TestUpdateQSOTagsInTheSameWrite checks that an edited QSO is tagged in the
// write that changes it, so it is never changed without the tag.
func TestUpdateQSOTagsInTheSameWrite(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	c := connect(t, Config{
		Logbook: f.log, Writer: tagFailingStore{f.log}, Stations: testStations,
		DXCC: dxcc.Default(), LoTW: lotw.NewStore(f.log.DB()), EQSL: eqsl.NewStore(f.log.DB()),
		Now: func() time.Time { return f.now },
	})

	text, isErr := call(t, c, "update_qso", args{"id": 1, "fields": map[string]string{"NAME": "Bob"}})

	require.False(t, isErr, text)
	q := f.get(t, 1)
	assert.Equal(t, "Bob", q.Name)
	assert.ElementsMatch(t, []string{"pota", AgentTag}, q.Tags)

	text, isErr = call(t, c, "update_qso", args{"id": 1, "fields": map[string]string{"NAME": "Carl"}})

	require.False(t, isErr, text)
	assert.ElementsMatch(t, []string{"pota", AgentTag}, f.get(t, 1).Tags, "a QSO tagged already is tagged once")
}

func TestUpdateQSOWithoutChange(t *testing.T) {
	f := newWriteFixture(t, seedQSOs()...)

	got := callOK[updated](t, f, "update_qso", args{"id": 1, "fields": map[string]string{"NAME": "Hiram"}})

	assert.Empty(t, got.Changes)
	assert.Equal(t, []string{"pota"}, f.get(t, 1).Tags, "nothing changed, so nothing is tagged")
}

func TestUpdateQSORefusesBadInput(t *testing.T) {
	tests := []struct {
		name string
		in   args
		want string
	}{
		{"unknown QSO", args{"id": 99, "fields": map[string]string{"NAME": "Bob"}}, "no QSO has id 99"},
		{"no fields", args{"id": 1}, "fields"},
		{"tags", args{"id": 1, "fields": map[string]string{"TAGS": ""}}, "tag_qsos"},
		{"unknown field", args{"id": 1, "fields": map[string]string{"COUNTRY": "Canada"}}, `"COUNTRY"`},
		{"bad value", args{"id": 1, "fields": map[string]string{"BAND": "21m"}}, `BAND: "21m" is not a band`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newWriteFixture(t, seedQSOs()...)
			before := f.get(t, 1)

			assert.Contains(t, callErr(t, f, "update_qso", tt.in), tt.want)

			assert.Equal(t, before, f.get(t, 1), "nothing changes")
		})
	}
}

type tagged struct {
	IDs  []int64  `json:"ids"`
	Tags []string `json:"tags"`
}

func TestTagQSOs(t *testing.T) {
	f := newWriteFixture(t, seedQSOs()...)

	got := callOK[tagged](t, f, "tag_qsos", args{"ids": []int64{2, 3}, "tags": []string{" Field Day ", "dx"}})

	assert.Equal(t, tagged{IDs: []int64{2, 3}, Tags: []string{"Field Day", "dx"}}, got)
	assert.Equal(t, []string{"dx", "Field Day"}, f.get(t, 2).Tags)
	assert.Equal(t, []string{"dx", "Field Day"}, f.get(t, 3).Tags)
	assert.Equal(t, []string{"pota"}, f.get(t, 1).Tags)

	callOK[tagged](t, f, "untag_qsos", args{"ids": []int64{2, 3, 99}, "tags": []string{"field day"}})
	assert.Equal(t, []string{"dx"}, f.get(t, 2).Tags)
	assert.Equal(t, []string{"dx"}, f.get(t, 3).Tags)
}

func TestTagQSOsRefusesBadInput(t *testing.T) {
	many := make([]int64, maxTagQSOs+1)
	for i := range many {
		many[i] = 1
	}
	tests := []struct {
		name string
		tool string
		in   args
		want string
	}{
		{"unknown QSO", "tag_qsos", args{"ids": []int64{1, 99}, "tags": []string{"dx"}}, "no QSO has id 99"},
		{"no QSOs", "tag_qsos", args{"ids": []int64{}, "tags": []string{"dx"}}, "ids"},
		{"too many QSOs", "tag_qsos", args{"ids": many, "tags": []string{"dx"}}, fmt.Sprint(maxTagQSOs)},
		{"no tags", "tag_qsos", args{"ids": []int64{1}, "tags": []string{" "}}, "tags"},
		{"too many tags", "tag_qsos", args{"ids": []int64{1}, "tags": []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}},
			fmt.Sprint(maxTagsPerCall)},
		{"comma", "tag_qsos", args{"ids": []int64{1}, "tags": []string{"a,b"}}, "comma"},
		{"untag agent", "untag_qsos", args{"ids": []int64{1}, "tags": []string{"dx", "Agent"}}, AgentTag},
		{"untag too many", "untag_qsos", args{"ids": many, "tags": []string{"pota"}}, fmt.Sprint(maxTagQSOs)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newWriteFixture(t, seedQSOs()...)
			require.NoError(t, f.log.Tag(t.Context(), []int64{1}, AgentTag))

			assert.Contains(t, callErr(t, f, tt.tool, tt.in), tt.want)

			assert.Equal(t, []string{AgentTag, "pota"}, f.get(t, 1).Tags, "nothing changes")
		})
	}
}

// failingWriter is a Writer whose every method fails.
type failingWriter struct{}

func (failingWriter) Add(context.Context, logbook.QSO) (logbook.QSO, error) {
	return logbook.QSO{}, errBoom
}
func (failingWriter) Update(context.Context, logbook.QSO) error       { return errBoom }
func (failingWriter) Tag(context.Context, []int64, ...string) error   { return errBoom }
func (failingWriter) Untag(context.Context, []int64, ...string) error { return errBoom }

func TestWriteToolsReportFailures(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	ro, err := logbook.OpenReadOnly(t.Context(), dbPath(t, f.log))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, ro.Close()) })
	c := connect(t, Config{
		Logbook: ro, Writer: failingWriter{}, Stations: testStations,
		DXCC: dxcc.Default(), LoTW: lotw.NewStore(ro.DB()), EQSL: eqsl.NewStore(ro.DB()),
		Now: func() time.Time { return f.now },
	})
	for tool, a := range map[string]args{
		"log_qso":    {"fields": map[string]string{"CALL": "K1ABC"}},
		"update_qso": {"id": 1, "fields": map[string]string{"NAME": "Bob"}},
		"tag_qsos":   {"ids": []int64{1}, "tags": []string{"dx"}},
		"untag_qsos": {"ids": []int64{1}, "tags": []string{"dx"}},
	} {
		text, isErr := call(t, c, tool, a)
		assert.True(t, isErr, tool)
		assert.Contains(t, text, "boom", tool)
	}
}

// dbPath returns the path of s's database file.
func dbPath(t *testing.T, s *logbook.SQLiteStore) string {
	t.Helper()
	var seq int
	var name, file string
	require.NoError(t, s.DB().QueryRowContext(t.Context(), "PRAGMA database_list").Scan(&seq, &name, &file))
	return file
}

// TestLogQSODuplicateAtOnce sends the same QSO twice at once, as an agent
// calling tools in parallel can, and logs it only once.
func TestLogQSODuplicateAtOnce(t *testing.T) {
	f := newWriteFixture(t)
	const calls = 4
	errs := make(chan bool, calls)
	var wg sync.WaitGroup
	for range calls {
		wg.Go(func() {
			res, err := f.client.CallTool(t.Context(), &mcp.CallToolParams{
				Name: "log_qso", Arguments: args{"fields": map[string]string{"CALL": "W1AW", "BAND": "20m", "MODE": "CW"}},
			})
			if assert.NoError(t, err) {
				errs <- res.IsError
			}
		})
	}
	wg.Wait()
	close(errs)
	var refused int
	for isErr := range errs {
		if isErr {
			refused++
		}
	}
	assert.Equal(t, calls-1, refused)
	assert.Equal(t, 1, f.count(t))
}

// busyWriter is a Writer that can't get the logbook's write lock.
type busyWriter struct{}

func (busyWriter) Add(context.Context, logbook.QSO) (logbook.QSO, error) {
	return logbook.QSO{}, fmt.Errorf("logbook: add qso: begin: %w", logbook.ErrBusy)
}
func (busyWriter) Update(context.Context, logbook.QSO) error {
	return fmt.Errorf("logbook: update qso 1: %w", logbook.ErrBusy)
}
func (busyWriter) Tag(context.Context, []int64, ...string) error {
	return fmt.Errorf("logbook: tag: %w", logbook.ErrBusy)
}
func (busyWriter) Untag(context.Context, []int64, ...string) error {
	return fmt.Errorf("logbook: untag: %w", logbook.ErrBusy)
}

func TestWriteToolsWhileLogbookBusy(t *testing.T) {
	f := newFixture(t, seedQSOs()...)
	c := connect(t, Config{
		Logbook: f.log, Writer: busyWriter{}, Stations: testStations,
		DXCC: dxcc.Default(), LoTW: lotw.NewStore(f.log.DB()), EQSL: eqsl.NewStore(f.log.DB()),
		Now: func() time.Time { return f.now },
	})
	for tool, a := range map[string]args{
		"log_qso":    {"fields": map[string]string{"CALL": "K1ABC"}},
		"update_qso": {"id": 1, "fields": map[string]string{"NAME": "Bob"}},
		"tag_qsos":   {"ids": []int64{1}, "tags": []string{"dx"}},
		"untag_qsos": {"ids": []int64{1}, "tags": []string{"dx"}},
	} {
		text, isErr := call(t, c, tool, a)
		assert.True(t, isErr, tool)
		assert.Contains(t, text, "jstlogger is busy writing the logbook", tool)
		assert.Contains(t, text, "nothing changed", tool)
		assert.Contains(t, text, "try again", tool)
	}
}
