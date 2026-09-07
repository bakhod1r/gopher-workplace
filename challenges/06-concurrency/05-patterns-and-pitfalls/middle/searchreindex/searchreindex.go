// Package searchreindex — Gopher Workplace challenge.
package searchreindex

import "context"

// IndexStats is the running total the rebuild reports when it finishes.
type IndexStats struct {
	Documents int
	Bytes     int
}

// RebuildIndex re-indexes every document with bounded parallelism and folds
// the per-document byte counts into one shared accumulator guarded by a mutex.
//
// Unlike an ordered result slice, the accumulator is written by every worker,
// so the lock is what makes the totals correct. The first indexing error
// cancels the rebuild and is returned with zero stats. A limit below 1 means 1.
//
// Examples:
//
//	RebuildIndex(live ctx, ["a" "bb"], 2, index)      => {2 30}
//	RebuildIndex(live ctx, ["a" "bad-1"], 2, index)   => errIndex
//	RebuildIndex(cancelled ctx, ["a"], 2, index)      => context.Canceled
func RebuildIndex(ctx context.Context, docs []string, limit int, index func(context.Context, string) (int, error)) (IndexStats, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
