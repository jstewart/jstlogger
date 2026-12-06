package logbook

import (
	"context"
	"errors"
	"fmt"
)

// Slot is a group of QSOs that count alike toward awards: QSOs with the
// same DXCC entity, band, mode and submode, confirmed through the same
// award services. Awards are worked out from slots rather than from every
// QSO, so a large logbook is summed up in one query.
type Slot struct {
	// DXCC is the DXCC entity number, 0 when the QSOs have none.
	DXCC int
	// Band is the ADIF band, "" when unknown.
	Band string
	// Mode and Submode are the ADIF mode and submode, "" when unknown.
	Mode, Submode string
	// LoTW and Card report whether the QSOs are confirmed (QSL received)
	// through LoTW and by paper card, the confirmations ARRL's awards
	// accept.
	LoTW, Card bool
	// QSOs is the number of QSOs in the slot.
	QSOs int
}

// slotsSelect returns the SELECT ... FROM part of the slots query, which
// groups the QSOs by what Slot holds, and the arguments of its
// placeholders, which come before those of any WHERE clause. The
// confirmation columns are built with qslStatusSQL from constants, never
// user input.
func slotsSelect() (string, []any, error) {
	lotw, lotwArgs, err := qslStatusSQL("rcvd", ServiceLoTW)
	if err != nil {
		return "", nil, fmt.Errorf("lotw confirmation: %w", err)
	}
	card, cardArgs, err := qslStatusSQL("rcvd", ServiceCard)
	if err != nil {
		return "", nil, fmt.Errorf("card confirmation: %w", err)
	}
	return "SELECT COALESCE(dxcc, 0), band, mode, submode, " +
		lotw + ", " + card + ", COUNT(*) FROM qso", append(lotwArgs, cardArgs...), nil
}

// Slots returns the slots of the QSOs matching e, ordered by DXCC entity,
// band, mode, submode, LoTW and card, or an error wrapping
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
	conds, whereArgs, err := exprConds(e)
	if err != nil {
		return nil, err
	}
	query, args, err := slotsSelect()
	if err != nil {
		return nil, err
	}
	args = append(args, whereArgs...)
	rows, err := s.db.QueryContext(ctx,
		query+where(conds)+" GROUP BY 1, 2, 3, 4, 5, 6 ORDER BY 1, 2, 3, 4, 5, 6", args...)
	if err != nil {
		return nil, fmt.Errorf("query slots: %w", err)
	}
	defer func() { err = errors.Join(err, closeRows(rows)) }()
	for rows.Next() {
		var sl Slot
		if err := rows.Scan(&sl.DXCC, &sl.Band, &sl.Mode, &sl.Submode, &sl.LoTW, &sl.Card, &sl.QSOs); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		out = append(out, sl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query slots: %w", err)
	}
	return out, nil
}
