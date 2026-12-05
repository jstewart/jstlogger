package logbook

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/migrations"
)

// openRawDB opens a bare SQLite database file under t.TempDir() with no
// migrations applied, and closes it when the test ends.
func openRawDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "raw.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, db.PingContext(t.Context()))
	return db
}

// userVersion reads PRAGMA user_version.
func userVersion(t *testing.T, db *sql.DB) int {
	t.Helper()
	var v int
	require.NoError(t, db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&v))
	return v
}

// schemaObjectExists reports whether sqlite_master has an object of the given
// type and name.
func schemaObjectExists(t *testing.T, db *sql.DB, typ, name string) bool {
	t.Helper()
	var n int
	err := db.QueryRowContext(t.Context(),
		"SELECT count(*) FROM sqlite_master WHERE type = ? AND name = ?", typ, name).Scan(&n)
	require.NoError(t, err)
	return n > 0
}

// testMigrations is a valid two-step synthetic migration set.
func testMigrations() fstest.MapFS {
	return fstest.MapFS{
		"0001_create_a.sql": {Data: []byte("CREATE TABLE a (x INTEGER);")},
		"0002_create_b.sql": {Data: []byte("CREATE TABLE b (y TEXT); INSERT INTO a (x) VALUES (1);")},
		"README.md":         {Data: []byte("not a migration")},
	}
}

func TestMigrateEmptyToLatest(t *testing.T) {
	db := openRawDB(t)

	require.NoError(t, migrate(t.Context(), db, testMigrations(), nil))

	assert.Equal(t, 2, userVersion(t, db))
	assert.True(t, schemaObjectExists(t, db, "table", "a"))
	assert.True(t, schemaObjectExists(t, db, "table", "b"))
}

func TestMigrateIsIdempotent(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()

	require.NoError(t, migrate(ctx, db, testMigrations(), nil))
	require.NoError(t, migrate(ctx, db, testMigrations(), nil))

	assert.Equal(t, 2, userVersion(t, db))
	var n int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM a").Scan(&n))
	assert.Equal(t, 1, n, "second run must not re-apply migration 2")
}

func TestMigrateAppliesOnlyPending(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	fsys := testMigrations()
	first := fstest.MapFS{"0001_create_a.sql": fsys["0001_create_a.sql"]}

	require.NoError(t, migrate(ctx, db, first, nil))
	assert.Equal(t, 1, userVersion(t, db))

	require.NoError(t, migrate(ctx, db, fsys, nil))
	assert.Equal(t, 2, userVersion(t, db))
	assert.True(t, schemaObjectExists(t, db, "table", "b"))
}

func TestMigrateFailureRollsBack(t *testing.T) {
	db := openRawDB(t)
	fsys := fstest.MapFS{
		"0001_ok.sql":  {Data: []byte("CREATE TABLE a (x INTEGER);")},
		"0002_bad.sql": {Data: []byte("CREATE TABLE b (y TEXT); INSERT INTO missing VALUES (1);")},
	}

	err := migrate(t.Context(), db, fsys, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "0002_bad.sql")
	assert.Equal(t, 1, userVersion(t, db))
	assert.True(t, schemaObjectExists(t, db, "table", "a"))
	assert.False(t, schemaObjectExists(t, db, "table", "b"), "failed migration must roll back")
}

func TestMigrateSchemaTooNew(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, "PRAGMA user_version = 5")
	require.NoError(t, err)

	err = migrate(ctx, db, testMigrations(), nil)

	require.ErrorIs(t, err, ErrSchemaTooNew)
	assert.Equal(t, 5, userVersion(t, db))
	assert.False(t, schemaObjectExists(t, db, "table", "a"))
}

func TestMigrateNegativeVersion(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, "PRAGMA user_version = -1")
	require.NoError(t, err)

	err = migrate(ctx, db, testMigrations(), nil)

	require.Error(t, err)
	assert.False(t, schemaObjectExists(t, db, "table", "a"))
}

func TestMigrateRejectsBadSets(t *testing.T) {
	sql1 := &fstest.MapFile{Data: []byte("CREATE TABLE a (x INTEGER);")}
	tests := []struct {
		name string
		fsys fstest.MapFS
		want string
	}{
		{"gap", fstest.MapFS{"0001_a.sql": sql1, "0003_c.sql": sql1}, "missing migration 2"},
		{"duplicate", fstest.MapFS{"0001_a.sql": sql1, "0001_b.sql": sql1}, "duplicate"},
		{"no number", fstest.MapFS{"init.sql": sql1}, "init.sql"},
		{"no description", fstest.MapFS{"0001.sql": sql1}, "0001.sql"},
		{"zero", fstest.MapFS{"0000_zero.sql": sql1}, "0000_zero.sql"},
		{"not numeric", fstest.MapFS{"00a1_x.sql": sql1}, "00a1_x.sql"},
		{"starts at two", fstest.MapFS{"0002_b.sql": sql1}, "missing migration 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openRawDB(t)

			err := migrate(t.Context(), db, tt.fsys, nil)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
			assert.Equal(t, 0, userVersion(t, db))
			assert.False(t, schemaObjectExists(t, db, "table", "a"), "nothing may be applied")
		})
	}
}

func TestMigrateRealMigrations(t *testing.T) {
	db := openRawDB(t)

	require.NoError(t, migrate(context.Background(), db, migrations.FS, nil))

	assert.Equal(t, 7, userVersion(t, db))
	for _, table := range []string{
		"qso", "qso_adif_field", "qso_confirmation", "tag", "qso_tag", "lotw_user", "lotw_sync", "lotw_qso_sync",
		"eqsl_ag", "eqsl_sync", "dxcc_cty",
	} {
		assert.True(t, schemaObjectExists(t, db, "table", table), "table %s", table)
	}
	for _, index := range []string{
		"qso_by_start", "qso_by_call", "qso_by_dxcc", "qso_by_band", "qso_by_mode",
		"qso_by_cont", "qso_by_itu_region", "qso_by_distance", "qso_worked_before",
		"qso_confirmation_by_rcvd", "qso_tag_by_tag",
		"qso_sort_call", "qso_sort_call_reverse", "qso_sort_band", "qso_sort_band_reverse",
		"qso_sort_mode", "qso_sort_mode_reverse", "qso_sort_country", "qso_sort_country_reverse",
		"qso_sort_state", "qso_sort_state_reverse", "qso_sort_cont", "qso_sort_cont_reverse",
	} {
		assert.True(t, schemaObjectExists(t, db, "index", index), "index %s", index)
	}
}

func TestMigrateAddsOperatorColumn(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	body, err := fs.ReadFile(migrations.FS, "0001_init.sql")
	require.NoError(t, err)
	require.NoError(t, migrate(ctx, db, fstest.MapFS{"0001_init.sql": {Data: body}}, nil))
	_, err = db.ExecContext(ctx,
		"INSERT INTO qso (uuid, start_utc, call, created_at, updated_at) VALUES ('u', 't', 'W1AW', 't', 't')")
	require.NoError(t, err)

	require.NoError(t, migrate(ctx, db, migrations.FS, nil))

	var operator string
	require.NoError(t, db.QueryRowContext(ctx, "SELECT operator FROM qso").Scan(&operator))
	assert.Empty(t, operator, "existing rows default to no operator")
}

func TestMigrateAddsLoTWTables(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	first := fstest.MapFS{}
	for _, name := range []string{"0001_init.sql", "0002_operator.sql"} {
		body, err := fs.ReadFile(migrations.FS, name)
		require.NoError(t, err)
		first[name] = &fstest.MapFile{Data: body}
	}
	require.NoError(t, migrate(ctx, db, first, nil))
	require.Equal(t, 2, userVersion(t, db))

	require.NoError(t, migrate(ctx, db, migrations.FS, nil))

	assert.Equal(t, 7, userVersion(t, db))
	_, err := db.ExecContext(ctx,
		"INSERT INTO lotw_user (call, last_upload) VALUES ('W1AW', '2026-11-01T12:00:00Z')")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		"INSERT INTO lotw_user (call, last_upload) VALUES ('W1AW', '2026-11-02T12:00:00Z')")
	require.Error(t, err, "call is the primary key")

	_, err = db.ExecContext(ctx, "INSERT INTO lotw_sync (id, synced_at) VALUES (1, '2026-11-01T12:00:00Z')")
	require.NoError(t, err)
	var etag, lastModified string
	require.NoError(t, db.QueryRowContext(ctx,
		"SELECT etag, last_modified FROM lotw_sync WHERE id = 1").Scan(&etag, &lastModified))
	assert.Empty(t, etag)
	assert.Empty(t, lastModified)
	_, err = db.ExecContext(ctx, "INSERT INTO lotw_sync (id, synced_at) VALUES (2, '2026-11-01T12:00:00Z')")
	require.Error(t, err, "lotw_sync holds a single row")
}

func TestMigrateAddsEQSLTables(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	first := fstest.MapFS{}
	for _, name := range []string{"0001_init.sql", "0002_operator.sql", "0003_lotw_users.sql"} {
		body, err := fs.ReadFile(migrations.FS, name)
		require.NoError(t, err)
		first[name] = &fstest.MapFile{Data: body}
	}
	require.NoError(t, migrate(ctx, db, first, nil))
	require.Equal(t, 3, userVersion(t, db))

	require.NoError(t, migrate(ctx, db, migrations.FS, nil))

	assert.Equal(t, 7, userVersion(t, db))
	_, err := db.ExecContext(ctx, "INSERT INTO eqsl_ag (call) VALUES ('W1AW')")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO eqsl_ag (call) VALUES ('W1AW')")
	require.Error(t, err, "call is the primary key")

	_, err = db.ExecContext(ctx, "INSERT INTO eqsl_sync (id, synced_at) VALUES (1, '2026-11-01T12:00:00Z')")
	require.NoError(t, err)
	var etag, lastModified string
	require.NoError(t, db.QueryRowContext(ctx,
		"SELECT etag, last_modified FROM eqsl_sync WHERE id = 1").Scan(&etag, &lastModified))
	assert.Empty(t, etag)
	assert.Empty(t, lastModified)
	_, err = db.ExecContext(ctx, "INSERT INTO eqsl_sync (id, synced_at) VALUES (2, '2026-11-01T12:00:00Z')")
	require.Error(t, err, "eqsl_sync holds a single row")
}

// backupRecorder is a migrate backup hook that records each call and
// returns err.
type backupRecorder struct {
	calls []int
	err   error
}

// hook is the backup hook to pass to migrate.
func (r *backupRecorder) hook(_ context.Context, from int) error {
	r.calls = append(r.calls, from)
	return r.err
}

func TestMigrateBacksUpBeforePending(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	fsys := testMigrations()
	require.NoError(t, migrate(ctx, db, fstest.MapFS{"0001_create_a.sql": fsys["0001_create_a.sql"]}, nil))
	var tableBAtBackup bool
	hook := func(_ context.Context, from int) error {
		assert.Equal(t, 1, from)
		tableBAtBackup = schemaObjectExists(t, db, "table", "b")
		return nil
	}

	require.NoError(t, migrate(ctx, db, fsys, hook))

	assert.False(t, tableBAtBackup, "backup must run before any migration is applied")
	assert.Equal(t, 2, userVersion(t, db))
}

func TestMigrateBackupHookCalls(t *testing.T) {
	tests := []struct {
		name  string
		setup string
		want  []int
	}{
		{"fresh database", "", nil},
		{"unversioned database with tables", "CREATE TABLE other (z INTEGER)", []int{0}},
		{"nothing pending", "CREATE TABLE a (x INTEGER); CREATE TABLE b (y TEXT); PRAGMA user_version = 2", nil},
		{"one pending", "CREATE TABLE a (x INTEGER); PRAGMA user_version = 1", []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openRawDB(t)
			if tt.setup != "" {
				_, err := db.ExecContext(t.Context(), tt.setup)
				require.NoError(t, err)
			}
			var r backupRecorder

			require.NoError(t, migrate(t.Context(), db, testMigrations(), r.hook))

			assert.Equal(t, tt.want, r.calls)
			assert.Equal(t, 2, userVersion(t, db))
		})
	}
}

func TestMigrateBackupFailureAppliesNothing(t *testing.T) {
	db := openRawDB(t)
	ctx := t.Context()
	fsys := testMigrations()
	require.NoError(t, migrate(ctx, db, fstest.MapFS{"0001_create_a.sql": fsys["0001_create_a.sql"]}, nil))
	errDisk := errors.New("disk full")
	r := backupRecorder{err: errDisk}

	err := migrate(ctx, db, fsys, r.hook)

	require.ErrorIs(t, err, errDisk)
	assert.Contains(t, err.Error(), "logbook: migrate: back up before migrating from version 1")
	assert.Equal(t, 1, userVersion(t, db))
	assert.False(t, schemaObjectExists(t, db, "table", "b"))
}
