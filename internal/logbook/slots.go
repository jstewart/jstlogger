package logbook

import (
	"context"
	"errors"
	"fmt"
)

// Slot is a group of QSOs that count alike toward awards: QSOs with the
// same DXCC entity, band, mode and submode. What a QSO would add toward an
// award is worked out from slots rather than from every QSO, so it costs
// one query however many QSOs there are.
type Slot struct {
	// DXCC is the DXCC entity number, 0 when the QSOs have none.
	DXCC int
	// Band is the ADIF band, "" when unknown.
	Band string
	// Mode and Submode are the ADIF mode and submode, "" when unknown.
	Mode, Submode string
	// QSOs is the number of QSOs in the slot.
	QSOs int
}

// slotsSelect is the SELECT ... FROM part of the slots query, which groups
// the QSOs by what Slot holds.
const slotsSelect = "SELECT COALESCE(dxcc, 0), band, mode, submode, COUNT(*) FROM qso"

// Slots returns the slots of the QSOs matching e, ordered by DXCC entity,
// band, mode and submode, or an error wrapping
// ErrInvalidFilter if a Filter in e is invalid. A nil e matches every QSO.
func (s *SQLiteStore) Slots(ctx context.Context, e Expr) ([]Slot, error) {
	out, err := s.slots(ctx, e)
	if err != nil {
		return nil, fmt.Errorf("logbook: award slots: %w", err)
	}
	return out, nil
}

// slots runs the query Slots does, returning its errors unwrapped.
func (s *SQLiteStore) slots(ctx context.Context, e Expr) (out []Slot, err error) {
	conds, args, err := exprConds(e)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		slotsSelect+where(conds)+" GROUP BY 1, 2, 3, 4 ORDER BY 1, 2, 3, 4", args...)
	if err != nil {
		return nil, fmt.Errorf("query slots: %w", err)
	}
	defer func() { err = errors.Join(err, closeRows(rows)) }()
	for rows.Next() {
		var sl Slot
		if err := rows.Scan(&sl.DXCC, &sl.Band, &sl.Mode, &sl.Submode, &sl.QSOs); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		out = append(out, sl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query slots: %w", err)
	}
	return out, nil
}
