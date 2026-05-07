package migrations

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	_ "modernc.org/sqlite"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestRunFromSliceSource(t *testing.T) {
	db := openDB(t)
	src := &SliceSource{Items: []Migration{
		{Version: 1, Description: "init", Filename: "V001__init.sql", SQL: `CREATE TABLE t (id INTEGER)`},
		{Version: 2, Description: "seed", Filename: "V002__seed.sql", SQL: `INSERT INTO t VALUES (1)`},
	}}
	if err := Run(context.Background(), db, src); err != nil {
		t.Fatal(err)
	}
	// Idempotent — second Run is a no-op.
	if err := Run(context.Background(), db, src); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM t").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("count: %d", n)
	}
}

func TestChecksumMismatch(t *testing.T) {
	db := openDB(t)
	src := &SliceSource{Items: []Migration{
		{Version: 1, Filename: "V001__init.sql", SQL: `CREATE TABLE t (id INTEGER)`},
	}}
	if err := Run(context.Background(), db, src); err != nil {
		t.Fatal(err)
	}
	// Edit the migration in place and re-run — must error.
	src.Items[0].SQL = `CREATE TABLE t (id TEXT)`
	src.Items[0].Checksum = "" // recompute
	err := Run(context.Background(), db, src)
	if !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("want ErrChecksumMismatch: %v", err)
	}
}

func TestFSSource(t *testing.T) {
	mfs := fstest.MapFS{
		"db/V001__init.sql": &fstest.MapFile{Data: []byte("CREATE TABLE t (id INTEGER)")},
		"db/V002__seed.sql": &fstest.MapFile{Data: []byte("INSERT INTO t VALUES (1)")},
		"db/README.md":      &fstest.MapFile{Data: []byte("ignored")},
	}
	src := NewFSSource(mfs, "db")
	migs, err := src.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) != 2 || migs[0].Version != 1 {
		t.Fatalf("listed: %+v", migs)
	}

	db := openDB(t)
	if err := Run(context.Background(), db, src); err != nil {
		t.Fatal(err)
	}
	st, err := Inspect(context.Background(), db, src)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Applied) != 2 || len(st.Pending) != 0 {
		t.Fatalf("status: %+v", st)
	}
}

// Ensures the test file compiles even when the sqlite import is unused
// in a particular build (e.g. on a CI without cgo).
var _ = os.PathSeparator
