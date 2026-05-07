package transactional

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "tx.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE t(id INTEGER PRIMARY KEY, v INTEGER)`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestWithTxCommits(t *testing.T) {
	db := openDB(t)
	err := WithTx(context.Background(), db, func(ctx context.Context) error {
		conn := Exec(ctx, db)
		_, err := conn.ExecContext(ctx, "INSERT INTO t(v) VALUES(1)")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM t").Scan(&n)
	if n != 1 {
		t.Fatalf("count after commit: %d", n)
	}
}

func TestWithTxRollsBack(t *testing.T) {
	db := openDB(t)
	custom := errors.New("application error")
	err := WithTx(context.Background(), db, func(ctx context.Context) error {
		_, _ = Exec(ctx, db).ExecContext(ctx, "INSERT INTO t(v) VALUES(2)")
		return custom
	})
	if !errors.Is(err, custom) {
		t.Fatalf("err: %v", err)
	}
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM t").Scan(&n)
	if n != 0 {
		t.Fatalf("count after rollback: %d", n)
	}
}

func TestNestedParticipates(t *testing.T) {
	db := openDB(t)
	err := WithTx(context.Background(), db, func(ctx context.Context) error {
		_, _ = Exec(ctx, db).ExecContext(ctx, "INSERT INTO t(v) VALUES(1)")
		// Nested call uses the same tx.
		return WithTx(ctx, db, func(ctx context.Context) error {
			_, _ = Exec(ctx, db).ExecContext(ctx, "INSERT INTO t(v) VALUES(2)")
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM t").Scan(&n)
	if n != 2 {
		t.Fatalf("count: %d", n)
	}
}

func TestExecFallback(t *testing.T) {
	db := openDB(t)
	conn := Exec(context.Background(), db)
	if _, err := conn.ExecContext(context.Background(), "INSERT INTO t(v) VALUES(99)"); err != nil {
		t.Fatal(err)
	}
}
