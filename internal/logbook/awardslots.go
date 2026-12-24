package logbook

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// AwardSlot is a group of QSOs that count alike toward awards: QSOs alike in
// everything AwardSlot holds. How far along an award is can be worked out from
// them with one query however many QSOs there are. Slot holds less, and is
// quicker to get, for checking what one QSO would add.
type AwardSlot struct {
	// DXCC is the DXCC entity number, 0 when the QSOs have none.
	DXCC int
	// State is the state or province in upper case, "" when unknown. Its
	// meaning depends on DXCC: "AL" is Alabama in the US, and the province
	// of Alessandria in Italy.
	State string
	// CQZ is the CQ zone, 0 when unknown.
	CQZ int
	// Continent is the continent code in upper case, such as "NA", "" when
	// unknown.
	Continent string
	// Band is the ADIF band, "" when unknown.
	Band string
	// Mode and Submode are the ADIF mode and submode, "" when unknown.
	Mode, Submode string
	// PropMode is the ADIF propagation mode in upper case, such as "SAT" for
	// QSOs through a satellite, "" when unknown.
	PropMode string
	// ConfirmedBy holds the services that confirmed each of the QSOs, such
	// as ServiceLoTW, in alphabetical order; nil when none did. They are kept
	// apart because awards accept different ones.
	ConfirmedBy []string
	// QSOs is the number of QSOs in the slot.
	QSOs int
}

// awardSlotKey holds the SQL expressions for the fields of AwardSlot that
// say which slot a QSO is in, in AwardSlot's order: everything but
// ConfirmedBy and QSOs.
var awardSlotKey = []string{
	"COALESCE(dxcc, 0)", "UPPER(TRIM(state))", "COALESCE(cqz, 0)", "UPPER(TRIM(cont))", "band", "mode", "submode",
	`COALESCE((SELECT UPPER(TRIM(f.value)) FROM qso_adif_field f
		WHERE f.qso_id = qso.id AND f.name = 'PROP_MODE'), '')`,
}

// awardSlotsSelect is the SELECT ... FROM part of the award slots query, which
// groups the QSOs by what AwardSlot holds. A QSO is confirmed by a service
// whose QSL status is received (Y), or verified (V), which ADIF used for a QSO
// already credited toward DXCC. The services are joined with newlines, which a
// service name never holds.
var awardSlotsSelect = "SELECT " + strings.Join(awardSlotKey, ", ") + `,
	COALESCE((SELECT GROUP_CONCAT(c.service, char(10) ORDER BY c.service) FROM qso_confirmation c
		WHERE c.qso_id = qso.id AND UPPER(TRIM(c.rcvd)) IN ('Y', 'V')), ''),
	COUNT(*) FROM qso`

// awardSlotsGroup groups and orders the award slots query by every column but
// the count.
const awardSlotsGroup = " GROUP BY 1, 2, 3, 4, 5, 6, 7, 8, 9 ORDER BY 1, 2, 3, 4, 5, 6, 7, 8, 9"

// AwardSlots returns the award slots of the QSOs matching e, ordered by
// AwardSlot's fields, or an error wrapping ErrInvalidFilter if a Filter in e is
// invalid. A nil e matches every QSO.
func (s *SQLiteStore) AwardSlots(ctx context.Context, e Expr) ([]AwardSlot, error) {
	out, err := s.awardSlots(ctx, e)
	if err != nil {
		return nil, fmt.Errorf("logbook: award slots: %w", err)
	}
	return out, nil
}

// awardSlots runs the query AwardSlots does, returning its errors unwrapped.
func (s *SQLiteStore) awardSlots(ctx context.Context, e Expr) (out []AwardSlot, err error) {
	conds, args, err := exprConds(e)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, awardSlotsSelect+where(conds)+awardSlotsGroup, args...)
	if err != nil {
		return nil, fmt.Errorf("query award slots: %w", err)
	}
	defer func() { err = errors.Join(err, closeRows(rows)) }()
	for rows.Next() {
		var (
			sl          AwardSlot
			confirmedBy string
		)
		if err := rows.Scan(&sl.DXCC, &sl.State, &sl.CQZ, &sl.Continent, &sl.Band, &sl.Mode, &sl.Submode,
			&sl.PropMode, &confirmedBy, &sl.QSOs); err != nil {
			return nil, fmt.Errorf("scan award slot: %w", err)
		}
		if confirmedBy != "" {
			sl.ConfirmedBy = strings.Split(confirmedBy, "\n")
		}
		out = append(out, sl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query award slots: %w", err)
	}
	return out, nil
}

// AwardSlotIDs returns the IDs of up to limit QSOs matching e that are in any
// of slots, newest first. A QSO is in a slot when it has the slot's values
// for every field but ConfirmedBy and QSOs, as AwardSlots reports them. It
// returns an error wrapping ErrInvalidFilter if a Filter in e is invalid.
func (s *SQLiteStore) AwardSlotIDs(ctx context.Context, e Expr, slots []AwardSlot, limit int) ([]int64, error) {
	if len(slots) == 0 || limit <= 0 {
		return nil, nil
	}
	conds, args, err := exprConds(e)
	if err != nil {
		return nil, fmt.Errorf("logbook: award slot ids: %w", err)
	}
	eq := make([]string, len(awardSlotKey))
	for i, x := range awardSlotKey {
		eq[i] = x + " = ?"
	}
	match := "(" + strings.Join(eq, " AND ") + ")"
	inSlot := make([]string, len(slots))
	for i, sl := range slots {
		inSlot[i] = match
		args = append(args, sl.DXCC, sl.State, sl.CQZ, sl.Continent, sl.Band, sl.Mode, sl.Submode, sl.PropMode)
	}
	conds = append(conds, "("+strings.Join(inSlot, " OR ")+")")
	args = append(args, limit)
	ids, err := s.queryIDs(ctx, "SELECT id FROM qso"+where(conds)+" ORDER BY start_utc DESC, id DESC LIMIT ?", args...)
	if err != nil {
		return nil, fmt.Errorf("logbook: award slot ids: %w", err)
	}
	return ids, nil
}
