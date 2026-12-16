package logbook

import (
	"context"
	"errors"
	"fmt"
)

// GroupBy is what CountBy groups QSOs by.
type GroupBy string

const (
	// ByBand groups by ADIF band.
	ByBand GroupBy = "band"
	// ByMode groups by submode, or by mode for QSOs without one, so FT4 is
	// counted as FT4 rather than MFSK.
	ByMode GroupBy = "mode"
	// ByCountry groups by country name, ignoring case.
	ByCountry GroupBy = "country"
	// ByContinent groups by continent code.
	ByContinent GroupBy = "continent"
	// ByMonth groups by the UTC month QSOs started in, such as "2026-12".
	ByMonth GroupBy = "month"
)

// GroupCount is the number of QSOs in one group.
type GroupCount struct {
	// Group is the group's value, such as "20m", or "" for QSOs without one.
	Group string
	// QSOs is the number of QSOs in the group.
	QSOs int
}

// groupSQL holds, for each GroupBy, the SQL expressions for the value shown,
// the value grouped by and the order of the groups.
var groupSQL = map[GroupBy]struct{ show, group, order string }{
	ByBand:      {"band", "band", "2 DESC, 1"},
	ByMode:      {modeName, modeName, "2 DESC, 1"},
	ByCountry:   {"MIN(country)", "country COLLATE NOCASE", "2 DESC, 1"},
	ByContinent: {"cont", "cont", "2 DESC, 1"},
	// Times are stored as RFC 3339 in UTC, so they start with the month.
	ByMonth: {"SUBSTR(start_utc, 1, 7)", "SUBSTR(start_utc, 1, 7)", "1 DESC"},
}

// CountBy counts the QSOs matching e in each group of by. Groups come with
// the most QSOs first, and months with the newest first. A nil e matches every
// QSO. It returns an error wrapping ErrInvalidFilter if by is not a known
// GroupBy or a Filter in e is invalid.
func (s *SQLiteStore) CountBy(ctx context.Context, e Expr, by GroupBy) ([]GroupCount, error) {
	out, err := s.countBy(ctx, e, by)
	if err != nil {
		return nil, fmt.Errorf("logbook: count qsos by %s: %w", by, err)
	}
	return out, nil
}

// countBy does what CountBy does, returning its errors unwrapped.
func (s *SQLiteStore) countBy(ctx context.Context, e Expr, by GroupBy) (out []GroupCount, err error) {
	g, ok := groupSQL[by]
	if !ok {
		return nil, fmt.Errorf("unknown group: %w", ErrInvalidFilter)
	}
	conds, args, err := exprConds(e)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+g.show+", COUNT(*) FROM qso"+where(conds)+" GROUP BY "+g.group+" ORDER BY "+g.order, args...)
	if err != nil {
		return nil, fmt.Errorf("query counts: %w", err)
	}
	defer func() { err = errors.Join(err, closeRows(rows)) }()
	for rows.Next() {
		var c GroupCount
		if err := rows.Scan(&c.Group, &c.QSOs); err != nil {
			return nil, fmt.Errorf("scan count: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query counts: %w", err)
	}
	return out, nil
}
