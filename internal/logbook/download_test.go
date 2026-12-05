package logbook

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/adif"
)

func TestDownloadService(t *testing.T) {
	for _, tc := range []struct {
		name   string
		header *adif.Header
		want   string
	}{
		{"no header", nil, ""},
		{"no PROGRAMID", &adif.Header{Fields: rec(t, "ADIF_VER", "3.1.4")}, ""},
		{"LoTW", &adif.Header{Fields: rec(t, "PROGRAMID", "LoTW")}, ServiceLoTW},
		{"LoTW any case and padded", &adif.Header{Fields: rec(t, "programid", " lotw ")}, ServiceLoTW},
		{"eQSL inbox", &adif.Header{Fields: rec(t, "PROGRAMID", "eQSL.cc DownloadInBox")}, ServiceEQSL},
		{"eQSL inbox any case", &adif.Header{Fields: rec(t, "PROGRAMID", "EQSL.CC downloadinbox")}, ServiceEQSL},
		{"eQSL other download", &adif.Header{Fields: rec(t, "PROGRAMID", "eQSL.cc DownloadADIF")}, ""},
		{"other program", &adif.Header{Fields: rec(t, "PROGRAMID", "LoTW Helper")}, ""},
		{"jstlogger", &adif.Header{Fields: rec(t, "PROGRAMID", "jstlogger")}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, DownloadService(tc.header))
		})
	}
}

func TestMoveDownloadQSL(t *testing.T) {
	for _, tc := range []struct {
		name    string
		service string
		in, out adif.Record
	}{
		{
			name:    "LoTW moves card fields to LoTW fields",
			service: ServiceLoTW,
			in:      minimal(t, "QSL_RCVD", "Y", "QSLRDATE", "20260920", "QSL_SENT", "Y", "QSLSDATE", "20260916", "GRIDSQUARE", "JO62QM"),
			out:     minimal(t, "LOTW_QSL_RCVD", "Y", "LOTW_QSLRDATE", "20260920", "LOTW_QSL_SENT", "Y", "LOTW_QSLSDATE", "20260916", "GRIDSQUARE", "JO62QM"),
		},
		{
			name:    "eQSL inbox sent is our eQSL received",
			service: ServiceEQSL,
			in:      minimal(t, "QSL_SENT", "Y", "QSLSDATE", "20260805", "QSL_SENT_VIA", "E"),
			out:     minimal(t, "EQSL_QSL_RCVD", "Y", "EQSL_QSLRDATE", "20260805", "QSL_SENT_VIA", "E"),
		},
		{
			name:    "field names in any case",
			service: ServiceLoTW,
			in:      minimal(t, "qsl_rcvd", "Y"),
			out:     minimal(t, "LOTW_QSL_RCVD", "Y"),
		},
		{
			name:    "a field the service already has is left in the card",
			service: ServiceLoTW,
			in:      minimal(t, "QSL_RCVD", "Y", "LOTW_QSL_RCVD", "N"),
			out:     minimal(t, "QSL_RCVD", "Y", "LOTW_QSL_RCVD", "N"),
		},
		{
			name:    "no service leaves the record alone",
			service: "",
			in:      minimal(t, "QSL_RCVD", "Y"),
			out:     minimal(t, "QSL_RCVD", "Y"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			orig := append(adif.Record(nil), tc.in...)
			assert.Equal(t, tc.out, MoveDownloadQSL(tc.in, tc.service))
			assert.Equal(t, orig, tc.in, "input record must not be modified")
		})
	}
}

func TestMoveDownloadQSLConfirmations(t *testing.T) {
	// The moved record converts to a confirmation of the service, not a card.
	q, err := QSOFromRecord(MoveDownloadQSL(minimal(t, "QSL_RCVD", "Y", "QSLRDATE", "20260920"), ServiceLoTW))
	require.NoError(t, err)
	require.Len(t, q.Confirmations, 1)
	assert.Equal(t, ServiceLoTW, q.Confirmations[0].Service)
	assert.Equal(t, "Y", q.Confirmations[0].Rcvd)
	assert.True(t, q.Confirmations[0].RcvdDate.Valid)
}
