package logbook

import (
	"context"
	"errors"
	"fmt"
)

// Briefs returns the QSOs matching e, oldest first, with only what checks
// of the log need: ID, StartUTC, Call, Band, FreqHz, Mode and Submode. It is
// lighter than Index for reading a whole log. It returns an error wrapping
// ErrInvalidFilter if a Filter in e is invalid. A nil e matches every QSO.
func (s *SQLiteStore) Briefs(ctx context.Context, e Expr) ([]QSO, error) {
	out, err := s.briefs(ctx, e)
	if err != nil {
		return nil, fmt.Errorf("logbook: briefs: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) briefs(ctx context.Context, e Expr) (out []QSO, err error) {
	conds, args, err := exprConds(e)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, start_utc, call, band, freq_hz, mode, submode FROM qso"+where(conds)+" ORDER BY start_utc, id", args...)
	if err != nil {
		return nil, fmt.Errorf("query briefs: %w", err)
	}
	defer func() { err = errors.Join(err, closeRows(rows)) }()
	for rows.Next() {
		var (
			q     QSO
			start string
		)
		if err := rows.Scan(&q.ID, &start, &q.Call, &q.Band, &q.FreqHz, &q.Mode, &q.Submode); err != nil {
			return nil, fmt.Errorf("scan brief: %w", err)
		}
		if q.StartUTC, err = parseTime(start); err != nil {
			return nil, fmt.Errorf("scan brief %d start_utc: %w", q.ID, err)
		}
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query briefs: %w", err)
	}
	return out, nil
}
