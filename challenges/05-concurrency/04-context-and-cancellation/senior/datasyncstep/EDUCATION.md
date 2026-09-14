# A Step Rooted in the Wrong Context

## Intuition

A context stored in a struct is a root, not a request. Deriving a step from it produces a context with a perfectly good timeout and no idea that the job it belongs to has a deadline, an operator, or an end — the caller's `ctx` parameter is decoration, and the sync outlives everything meant to bound it.

## Approach

1. Derive the step context from the `ctx` argument: `context.WithTimeout(ctx, budget)`.
2. The effective deadline becomes the earlier of the job's and the per-table budget.
3. `defer cancel()` to release the per-table timer.
4. Keep `s.base` for work that genuinely belongs to the syncer's own lifetime.

## Solution

```go
// Package datasyncstep — Gopher Workplace challenge.
package datasyncstep

import (
	"context"
	"time"
)

// ApplyTable copies one table across to the replica warehouse.
type ApplyTable func(ctx context.Context, table string) error

// Syncer copies tables on behalf of a scheduled sync job. The base context is
// the process-lifetime root the syncer was built with; every actual sync runs
// under the *caller's* context, which carries the job's deadline and the
// operator's cancel.
type Syncer struct {
	base  context.Context
	apply ApplyTable
}

// NewSyncer builds a syncer rooted at the process context.
func NewSyncer(apply ApplyTable) *Syncer {
	return &Syncer{base: context.Background(), apply: apply}
}

// step copies one table under its own per-table budget, which may only shorten
// the caller's remaining time.
func (s *Syncer) step(ctx context.Context, budget time.Duration, table string) error {
	stepCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	return s.apply(stepCtx, table)
}

// SyncTables copies every table in order and reports how many completed.
//
// Examples:
//
//	SyncTables(ctx, 3 tables, time.Minute)          => 3, nil
//	SyncTables(expired ctx, 3 tables, time.Minute)  => 0, context.DeadlineExceeded
//	SyncTables(ctx, 3 tables, table 1 failing)      => 1, errCopyFailed
func (s *Syncer) SyncTables(ctx context.Context, tables []string, perTable time.Duration) (int, error) {
	synced := 0
	for _, table := range tables {
		if err := s.step(ctx, perTable, table); err != nil {
			return synced, err
		}
		synced++
	}
	return synced, nil
}
```

## Walkthrough

- `job_deadline_already_past` hands in a context whose deadline is long gone.
- Derived correctly, the step context is born expired, the warehouse client returns `context.DeadlineExceeded`, and nothing is copied.
- Rooted at `s.base`, the step context is fresh and healthy: all three tables are copied and the job reports `3, nil` well past its deadline.
- `operator_stops_the_job` covers the other lost signal, with a bounded wait so the leak is reported rather than hung on.

## Pitfalls

- The defect: `step` derives from the struct's `base` context, discarding the caller's deadline and cancel. Fix: derive from `ctx`.
- Storing a request context in a struct field at all — it outlives the request it came from.
- `context.Background()` inline, which is the same mistake without the field to blame.
- Assuming a per-step timeout is a bound on the whole job: N steps of one minute is N minutes.
