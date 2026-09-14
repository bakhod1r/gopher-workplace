// Package scattergather — Gopher Workplace challenge.
package scattergather

import "context"

// SearchIndex scatters one query across every index shard at the same time and
// gathers the hits back into a single merged result list, sorted so the answer
// does not depend on which shard replied first.
//
// The shards share one cancellable context: the first shard error cancels the
// others, because a partial result set silently missing a shard is worse than
// an error the caller can retry.
//
// Examples:
//
//	SearchIndex(live ctx, "go", ["s1" "s2"], search) => merged sorted hits
//	SearchIndex(live ctx, "go", ["bad-s"], search)   => errShard
//	SearchIndex(cancelled ctx, "go", ["s1"], search) => context.Canceled
func SearchIndex(ctx context.Context, query string, shards []string, search func(context.Context, string, string) ([]string, error)) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
