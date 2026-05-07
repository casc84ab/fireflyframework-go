# `orchestration`

> **Tier:** Platform · **Status:** Full · **Java original:** `firefly-common-domain` orchestration · **.NET project:** `FireflyFramework.Orchestration`

## Overview

`orchestration` ships the three classic **distributed-transaction
engines** every Firefly platform agrees on:

| Engine     | Topology                      | Compensation              |
|------------|-------------------------------|---------------------------|
| `Saga`     | Sequential steps              | Reverse-order, configurable policy |
| `Workflow` | DAG with parallel branches    | None — fail-fast           |
| `TCC`      | Try-all then Confirm-all      | Cancel-tried-on-Try-failure |

Each engine accepts a typed step / participant / node, runs in the
caller's goroutine, and respects `context.Context` cancellation.

## `Saga`

Sequential execution with reverse-order compensation on any step
failure.

```go
saga := orchestration.Saga{
    Name:   "checkout",
    Policy: orchestration.CompensateBestEffort, // or CompensateStopOnError
    Steps: []orchestration.Step{
        {Name: "reserve", Execute: reserve, Compensate: releaseStock},
        {Name: "charge",  Execute: charge,  Compensate: refund},
        {Name: "ship",    Execute: ship},
    },
}
out, err := saga.Run(ctx)
// out.Status:        "completed" | "compensated" | "failed"
// out.StepsExecuted: ["reserve","charge","ship"]
// out.StepsRolled:   reverse-order names of compensations that ran
```

`CompensationPolicy`:
* `CompensateBestEffort` (default) — log + continue compensating
  remaining steps even if one Compensate fails.
* `CompensateStopOnError` — abort rollback at first Compensate
  failure; surface a `*CompensationError` wrapping the original.

## `Workflow`

DAG of `Node`s with `DependsOn` declarations. Independent nodes run
in parallel; first node error short-circuits the run.

```go
w := orchestration.Workflow{
    Name: "approval",
    Nodes: []orchestration.Node{
        {Name: "credit-check"},
        {Name: "fraud-scan"},
        {Name: "approve", DependsOn: []string{"credit-check","fraud-scan"}},
    },
}
err := w.Run(ctx)
```

Cycle detection happens up-front; an unreachable node aborts the run
with `"no progress (dependency cycle?)"`.

## `TCC`

Try-Confirm-Cancel. Try-all participants; Confirm-all on success;
Cancel-tried participants on any Try failure.

```go
t := orchestration.TCC{
    Name: "transfer",
    Participants: []orchestration.TCCParticipant{
        {Name: "debit",  Try: tryDebit,  Confirm: confirmDebit,  Cancel: cancelDebit},
        {Name: "credit", Try: tryCredit, Confirm: confirmCredit, Cancel: cancelCredit},
    },
}
err := t.Run(ctx)
```

## Public surface

```go
type Step struct {
    Name       string
    Execute    func(ctx) error
    Compensate func(ctx) error
}

type Saga struct {
    Name   string
    Steps  []Step
    Policy CompensationPolicy
}
func (*Saga) Run(ctx) (Outcome, error)

type CompensationPolicy int  // CompensateBestEffort | CompensateStopOnError
type CompensationError struct { Step string; Original, Compensate error }
func IsCompensationError(error) bool

type Node struct {
    Name      string
    DependsOn []string
    Run       func(ctx) error
}
type Workflow struct { Name string; Nodes []Node }
func (*Workflow) Run(ctx) error

type TCCParticipant struct {
    Name             string
    Try, Confirm, Cancel func(ctx) error
}
type TCC struct { Name string; Participants []TCCParticipant }
func (*TCC) Run(ctx) error
```

## Testing

```bash
cd orchestration
go test ./...
```

Covers happy-path completion, reverse-order compensation, the two
compensation policies, parallel DAG node execution, fail-fast on
upstream error, and TCC try / confirm / cancel orderings.
