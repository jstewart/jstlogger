package logbook

import (
	"strings"

	"github.com/jstewart/jstlogger/internal/adif"
)

// downloadMoves maps, for each service whose downloads report its own
// confirmations in the card QSL fields, each such field to the field it
// stands for.
//
// A LoTW report's card fields are LoTW's: QSL_RCVD=Y means matched on
// LoTW. An eQSL inbox lists the eQSLs other stations sent us, each from the
// sender's side, so its QSL_SENT and QSLSDATE are our eQSL received.
var downloadMoves = map[string]map[string]string{
	ServiceLoTW: {
		fieldQSLSent:     fieldLoTWQSLSent,
		fieldQSLRcvd:     fieldLoTWQSLRcvd,
		fieldQSLSentDate: fieldLoTWQSLSentDate,
		fieldQSLRcvdDate: fieldLoTWQSLRcvdDate,
	},
	ServiceEQSL: {
		fieldQSLSent:     fieldEQSLQSLRcvd,
		fieldQSLSentDate: fieldEQSLQSLRcvdDate,
	},
}

// DownloadService returns the confirmation service whose own download h
// heads, ServiceLoTW for a LoTW report or ServiceEQSL for an eQSL.cc inbox,
// or "" for any other file. It goes by the header's PROGRAMID. Pass the
// result to MoveDownloadQSL for each of the file's records.
func DownloadService(h *adif.Header) string {
	if h == nil {
		return ""
	}
	id, _ := h.Fields.Get("PROGRAMID")
	id = strings.ToLower(strings.TrimSpace(id))
	switch {
	case id == "lotw":
		return ServiceLoTW
	case strings.HasPrefix(id, "eqsl.cc") && strings.Contains(id, "inbox"):
		return ServiceEQSL
	}
	return ""
}

// MoveDownloadQSL returns r with the card QSL fields that a download from
// service uses for that service's confirmations renamed to the service's own
// fields, so QSOFromRecord records them as that service's confirmation
// rather than a card. A field is left where it is when r already has the
// field it would move to. r itself is not modified, and is returned as is
// when service is "" or has no such fields.
func MoveDownloadQSL(r adif.Record, service string) adif.Record {
	moves := downloadMoves[service]
	if len(moves) == 0 {
		return r
	}
	out := make(adif.Record, len(r))
	copy(out, r)
	for i, f := range out {
		to, ok := moves[strings.ToUpper(strings.TrimSpace(f.Name))]
		if !ok {
			continue
		}
		if _, taken := r.Get(to); taken {
			continue
		}
		out[i].Name = to
	}
	return out
}
