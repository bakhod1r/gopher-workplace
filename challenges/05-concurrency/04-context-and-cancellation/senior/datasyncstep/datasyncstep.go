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
	// CHANGE CODE BELOW THIS LINE
	stepCtx, cancel := context.WithTimeout(s.base, budget)
	// CHANGE CODE ABOVE THIS LINE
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
