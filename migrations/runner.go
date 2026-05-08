package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ErrChecksumMismatch is returned when an applied migration's recorded
// checksum no longer matches the on-disk file (i.e. someone edited a
// committed migration — never do this).
var ErrChecksumMismatch = errors.New("firefly/migrations: checksum mismatch")

// Migration is a single resolved migration, ready to apply.
type Migration struct {
	Version     int
	Description string
	Filename    string
	SQL         string
	Checksum    string
}

// Source produces the ordered list of migrations to apply. Implementations
// satisfy this from a directory, an embed.FS, or a static slice.
type Source interface {
	List() ([]Migration, error)
}

// FSSource lists migrations from any [io/fs.FS] — perfect for embed.FS.
type FSSource struct {
	FS  fs.FS
	Dir string
}

// NewFSSource returns a FSSource rooted at dir within fsys.
func NewFSSource(fsys fs.FS, dir string) *FSSource { return &FSSource{FS: fsys, Dir: dir} }

var migrationNameRE = regexp.MustCompile(`^V(\d+)__([A-Za-z0-9_-]+)\.sql$`)

// List implements [Source].
func (s *FSSource) List() ([]Migration, error) {
	entries, err := fs.ReadDir(s.FS, s.Dir)
	if err != nil {
		return nil, err
	}
	out := make([]Migration, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := migrationNameRE.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		v, _ := strconv.Atoi(m[1])
		body, err := fs.ReadFile(s.FS, path.Join(s.Dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, Migration{
			Version:     v,
			Description: strings.ReplaceAll(m[2], "_", " "),
			Filename:    e.Name(),
			SQL:         string(body),
			Checksum:    checksum(body),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// SliceSource is a hand-built list of migrations — useful in tests.
type SliceSource struct{ Items []Migration }

// List implements [Source].
func (s *SliceSource) List() ([]Migration, error) {
	out := append([]Migration(nil), s.Items...)
	for i := range out {
		if out[i].Checksum == "" {
			out[i].Checksum = checksum([]byte(out[i].SQL))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

func checksum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Run applies every migration not yet recorded in the firefly_migrations
// table. It is idempotent — repeated calls do nothing once everything
// is up to date.
func Run(ctx context.Context, db *sql.DB, src Source) error {
	if _, err := db.ExecContext(ctx, ddlCreate); err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}
	migs, err := src.List()
	if err != nil {
		return err
	}
	applied, err := loadApplied(ctx, db)
	if err != nil {
		return err
	}
	for _, m := range migs {
		if rec, ok := applied[m.Version]; ok {
			if rec.Checksum != m.Checksum {
				return fmt.Errorf("%w: V%d (%s)", ErrChecksumMismatch, m.Version, m.Filename)
			}
			continue
		}
		if err := applyOne(ctx, db, m); err != nil {
			return fmt.Errorf("V%d (%s): %w", m.Version, m.Filename, err)
		}
	}
	return nil
}

const ddlCreate = `
CREATE TABLE IF NOT EXISTS firefly_migrations (
    version     INTEGER     PRIMARY KEY,
    description TEXT        NOT NULL,
    filename    TEXT        NOT NULL,
    checksum    TEXT        NOT NULL,
    applied_at  TIMESTAMP   NOT NULL
)`

// appliedRecord mirrors a row in firefly_migrations.
type appliedRecord struct {
	Version  int
	Checksum string
}

func loadApplied(ctx context.Context, db *sql.DB) (map[int]appliedRecord, error) {
	rows, err := db.QueryContext(ctx, `SELECT version, checksum FROM firefly_migrations`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[int]appliedRecord)
	for rows.Next() {
		var r appliedRecord
		if err := rows.Scan(&r.Version, &r.Checksum); err != nil {
			return nil, err
		}
		out[r.Version] = r
	}
	return out, rows.Err()
}

func applyOne(ctx context.Context, db *sql.DB, m Migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO firefly_migrations (version, description, filename, checksum, applied_at) VALUES (?, ?, ?, ?, ?)`,
		m.Version, m.Description, m.Filename, m.Checksum, time.Now().UTC(),
	); err != nil {
		return err
	}
	return tx.Commit()
}

// Status returns the list of applied + pending migrations for inspection.
type Status struct {
	Applied []Migration
	Pending []Migration
}

// Inspect returns a Status snapshot.
func Inspect(ctx context.Context, db *sql.DB, src Source) (Status, error) {
	migs, err := src.List()
	if err != nil {
		return Status{}, err
	}
	applied, err := loadApplied(ctx, db)
	if err != nil {
		return Status{}, err
	}
	var s Status
	for _, m := range migs {
		if _, ok := applied[m.Version]; ok {
			s.Applied = append(s.Applied, m)
		} else {
			s.Pending = append(s.Pending, m)
		}
	}
	return s, nil
}
