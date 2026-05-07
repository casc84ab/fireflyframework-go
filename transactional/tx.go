package transactional

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// DBTX is the common subset of [sql.DB] and [sql.Tx] used by repositories.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type ctxKey struct{}

var txKey ctxKey

// WithTx runs fn inside a database transaction. Commits on nil error,
// rolls back otherwise. Nested calls reuse the outer transaction.
func WithTx(ctx context.Context, db *sql.DB, fn func(ctx context.Context) error) error {
	if existing, ok := TxFromContext(ctx); ok {
		// Nested participation — reuse the outer tx. Commit/rollback is
		// owned by the outer caller.
		_ = existing
		return fn(ctx)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	ctx = context.WithValue(ctx, txKey, tx)
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
	}()
	if err := fn(ctx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// TxFromContext returns the active transaction (if any) and a boolean.
func TxFromContext(ctx context.Context) (*sql.Tx, bool) {
	v, ok := ctx.Value(txKey).(*sql.Tx)
	return v, ok
}

// Exec returns the active [DBTX] from ctx, falling back to db when no
// transaction is in flight. Repositories use it to remain transaction-aware
// without explicit branching.
func Exec(ctx context.Context, db DBTX) DBTX {
	if tx, ok := TxFromContext(ctx); ok {
		return tx
	}
	return db
}
