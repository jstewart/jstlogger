package lotw

import (
	"strings"
	"time"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// MatchWindow is how far apart the start times of a report record and a
// logged QSO may be for them to match.
const MatchWindow = 15 * time.Minute

// Match finds the logged QSO that a LoTW report record confirms. A QSO
// matches when its station callsign, call and band equal those of the
// record, ignoring case, its mode is in the same mode group, and it
// started within MatchWindow of the record. Of the matching QSOs, the one
// closest in time wins, and the earlier one in qsos wins a tie. Match
// returns the index of that QSO in qsos, and false when none matches.
func Match(rec ReportRecord, qsos []logbook.QSO) (int, bool) {
	group := ModeGroup(LoTWMode(rec.Mode, rec.Submode))
	if group == "" {
		return -1, false
	}
	best, bestDiff := -1, time.Duration(0)
	for i, q := range qsos {
		if !strings.EqualFold(strings.TrimSpace(q.StationCallsign), rec.StationCallsign) ||
			!strings.EqualFold(strings.TrimSpace(q.Call), rec.Call) ||
			!strings.EqualFold(strings.TrimSpace(q.Band), rec.Band) ||
			ModeGroup(LoTWMode(q.Mode, q.Submode)) != group {
			continue
		}
		diff := q.StartUTC.Sub(rec.Start).Abs()
		if diff > MatchWindow {
			continue
		}
		if best < 0 || diff < bestDiff {
			best, bestDiff = i, diff
		}
	}
	return best, best >= 0
}
