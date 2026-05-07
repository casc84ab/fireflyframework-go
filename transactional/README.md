# `transactional`

> **Tier:** Platform · **Status:** Full · **Java original:** Spring `@Transactional` · **.NET project:** `System.Transactions.TransactionScope`

## Overview

`transactional` provides Spring-`@Transactional`-equivalent
**context-bound transaction management** for `database/sql.DB`. The
canonical service shape:

```go
err := transactional.WithTx(ctx, db, func(ctx context.Context) error {
    // every repository call here uses the same *sql.Tx via TxFromContext.
    if _, err := transactional.Exec(ctx, db).ExecContext(ctx, "INSERT …"); err != nil {
        return err
    }
    return repo.Save(ctx, order)
})
```

`WithTx` opens a transaction, stores it on the context, calls `fn`,
commits on nil error, rolls back otherwise. Repositories that want to
participate read the transaction off the context with `TxFromContext`
(or use the convenience `Exec` helper) and fall back to the supplied
`DBTX` when no transaction is active.

## Why not `BeginTx` directly?

`*sql.DB.BeginTx(ctx, ...)` returns a `*sql.Tx` you must manually
commit / rollback in every code path. `WithTx` lifts the boilerplate:

* Commit on `fn` returning nil.
* Rollback on any non-nil error from `fn`.
* Rollback on panic (re-raised after rollback).
* Nested `WithTx` calls reuse the outer transaction (Spring's
  `Propagation.REQUIRED`).

## Mental model

```
WithTx(ctx, db, fn) ─┐
                     │ db.BeginTx(ctx)
                     │   │
                     │   ▼
                     │ ctx2 := context.WithValue(ctx, txKey, tx)
                     │   │
                     │   ▼
                     │ err = fn(ctx2)        ← repo calls Exec(ctx2, db) → tx
                     │   │
       ┌─────────────┘
       │
       ▼
   err == nil ? Commit() : Rollback()
   panic       ? Rollback() then re-panic
```

## Public surface

```go
type DBTX interface {
    ExecContext(ctx, query, args...) (sql.Result, error)
    QueryContext(ctx, query, args...) (*sql.Rows, error)
    QueryRowContext(ctx, query, args...) *sql.Row
}

func WithTx(ctx, *sql.DB, func(ctx) error) error
func TxFromContext(ctx) (*sql.Tx, bool)
func Exec(ctx, db DBTX) DBTX
```

`Exec(ctx, db)` returns `tx` if one is active on the context,
otherwise `db` — exactly what every repository wants.

## Quick start

```go
import (
    "context"
    "database/sql"
    "github.com/fireflyframework/fireflyframework-go/transactional"
)

type OrderRepo struct{ db *sql.DB }

func (r *OrderRepo) Save(ctx context.Context, o Order) error {
    conn := transactional.Exec(ctx, r.db) // tx if active, db otherwise
    _, err := conn.ExecContext(ctx, `INSERT INTO orders (id, total) VALUES ($1, $2)`, o.ID, o.Total)
    return err
}

// Service composition:
err := transactional.WithTx(ctx, db, func(ctx context.Context) error {
    if err := orderRepo.Save(ctx, order); err != nil { return err }
    return inventoryRepo.Reserve(ctx, order.Items)
})
// Both Save and Reserve participate in the same transaction.
```

## Testing

```bash
cd transactional
go test ./...
```

Covers commit on success, rollback on error, nested participation
(Save + Save inside a single outer tx), and the `Exec` fallback when
no tx is active.
