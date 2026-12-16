package logbook

import "context"

// Store persists QSOs, their confirmations and tags.
//
//go:generate go tool mockgen -source=store.go -destination=mock/store.go -package=mock
type Store interface {
	// Add stores a new QSO and returns it with its ID, UUID and derived
	// fields filled in.
	Add(ctx context.Context, q QSO) (QSO, error)
	// Get returns the QSO with the given ID, or ErrNotFound.
	Get(ctx context.Context, id int64) (QSO, error)
	// Update replaces the stored QSO with q.ID, or returns ErrNotFound.
	Update(ctx context.Context, q QSO) error
	// Delete removes the QSO with the given ID, or returns ErrNotFound.
	Delete(ctx context.Context, id int64) error
	// DeleteMany removes every QSO with the given IDs in one transaction:
	// all of them or, if any ID is unknown, none, returning an error wrapping
	// ErrNotFound. No IDs is a no-op.
	DeleteMany(ctx context.Context, ids []int64) error
	// List returns one page of QSOs matching f, newest first.
	List(ctx context.Context, f Filter, page PageRequest) (Page, error)
	// Count returns the number of QSOs matching e. A nil e matches every
	// QSO.
	Count(ctx context.Context, e Expr) (int, error)
	// Index returns up to limit QSOs matching e, in sort's order (DefaultSort
	// is newest first), starting at row offset (0 is the first), without
	// their fields, confirmations or tags. A nil e matches every QSO.
	Index(ctx context.Context, e Expr, sort Sort, offset, limit int) ([]QSO, error)
	// IndexOf returns the row number of the QSO with the given ID in Index's
	// ordering by sort of the QSOs matching e, or ErrNotFound. A nil e
	// matches every QSO.
	IndexOf(ctx context.Context, e Expr, sort Sort, id int64) (int, error)
	// Search returns the row number, in Index's ordering by sort of the QSOs
	// matching within, of the first QSO after row from that also matches
	// match, or of the last one before row from when backward is true. From
	// may lie outside the rows: -1 searches forward from the first row and a
	// from at or past the last row searches backward from the last. It
	// returns ErrNotFound when no such QSO exists. A nil within or match
	// matches every QSO.
	Search(ctx context.Context, within, match Expr, sort Sort, from int, backward bool) (int, error)
	// IDs returns the IDs of every QSO matching e in Index's ordering for
	// DefaultSort (newest first), or nil when none match. A nil e matches every
	// QSO.
	IDs(ctx context.Context, e Expr) ([]int64, error)
	// Slots groups the QSOs matching e into award slots: QSOs with the same
	// DXCC entity, band, mode and submode. A nil e matches every QSO.
	Slots(ctx context.Context, e Expr) ([]Slot, error)
	// AwardSlots groups the QSOs matching e by everything awards count,
	// including the state, CQ zone and the services that confirmed them. A
	// nil e matches every QSO.
	AwardSlots(ctx context.Context, e Expr) ([]AwardSlot, error)
	// Tag applies tags to each of the given QSOs, creating tags as needed.
	Tag(ctx context.Context, qsoIDs []int64, tags ...string) error
	// Untag removes tags from each of the given QSOs.
	Untag(ctx context.Context, qsoIDs []int64, tags ...string) error
	// Tags returns every tag.
	Tags(ctx context.Context) ([]Tag, error)
	// TagsFor returns the tags of each of the given QSOs, keyed by QSO ID,
	// using one query, in name order ignoring case within each QSO. QSOs
	// without tags and unknown IDs are absent. No IDs returns nil.
	TagsFor(ctx context.Context, ids []int64) (map[int64][]string, error)
	// Import stores qsos in a single transaction, skipping duplicates, and
	// applies tags to each QSO it stores (in addition to the QSO's own
	// Tags). Duplicates are not updated and are not tagged. If any QSO
	// fails, nothing is stored. It is for QSOs logged in jstlogger: one
	// without a MyGridsquare is measured from the configured station grid.
	Import(ctx context.Context, qsos []QSO, tags []string) (ImportResult, error)
	// ImportFile is Import for QSOs read from a file, which were logged
	// elsewhere: a QSO's distance is derived only from its own grids, never
	// from the configured station grid.
	ImportFile(ctx context.Context, qsos []QSO, tags []string) (ImportResult, error)
	// Each calls fn for every QSO matching f, oldest first (StartUTC
	// ascending, then ID ascending), with fields, confirmations and tags
	// loaded. It stops and returns fn's error if fn fails.
	Each(ctx context.Context, f Filter, fn func(QSO) error) error
}
