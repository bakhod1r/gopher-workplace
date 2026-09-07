// Package batchcommitter — Gopher Workplace challenge.
package batchcommitter

import (
	"sync"
	"sync/atomic"
)

// Committer implements group commit, the trick every write-ahead log uses to
// survive a write-heavy workload: instead of each writer flushing its own
// record, whichever writer arrives while no flush is running becomes the
// leader for the current batch. It takes everything pending, flushes it in one
// call, and wakes the followers — whose records went out in that same batch.
// A thousand writers a second cost a handful of flushes, not a thousand.
type Committer struct {
	mu         sync.Mutex
	cond       *sync.Cond
	pending    []string
	gen        int64 // generation currently accepting records
	lastDone   int64 // highest generation whose flush has completed
	committing bool
	flush      func(batch []string)
	batches    atomic.Int64
	records    atomic.Int64
}

// NewCommitter returns a Committer that flushes batches with flush.
//
// Examples:
//
//	NewCommitter(func([]string) {}).Batches() => 0
func NewCommitter(flush func(batch []string)) *Committer {
	// TODO(candidate): build the Committer and attach the Cond to its mutex.
	panic("not implemented")
}

// Add appends a record and returns only once that record has been flushed. It
// returns the generation number of the batch the record went out in. Callers
// that arrive together share a batch and therefore share one flush call.
//
// Examples:
//
//	c := NewCommitter(f); c.Add("r1")             => 1
//	c := NewCommitter(f); c.Add("r1"); c.Add("r2") => 1, then 2
func (c *Committer) Add(record string) int64 {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Batches returns how many flush calls have been made.
func (c *Committer) Batches() int64 {
	return c.batches.Load()
}

// Records returns how many records have been flushed in total.
func (c *Committer) Records() int64 {
	return c.records.Load()
}

// Pending returns how many records are waiting for a flush.
func (c *Committer) Pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pending)
}
