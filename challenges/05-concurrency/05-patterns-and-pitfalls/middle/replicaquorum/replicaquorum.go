// Package replicaquorum — Gopher Workplace challenge.
package replicaquorum

import (
	"context"
	"errors"
)

// ErrQuorumNotReached reports that too few replicas acknowledged the write.
var ErrQuorumNotReached = errors.New("quorum not reached")

// WriteQuorum writes one record to every replica at the same time and returns
// as soon as quorum replicas have acknowledged it — the remaining replicas are
// cancelled rather than waited for, which is what keeps p99 write latency off
// the slowest node in the cluster.
//
// The acknowledging replica names come back sorted. A quorum below 1 counts as
// 1, and a quorum larger than the replica set can never be reached.
//
// Examples:
//
//	WriteQuorum(live ctx, rec, ["ok-a" "ok-b" "slow-c"], 2, write) => ["ok-a" "ok-b"]
//	WriteQuorum(live ctx, rec, ["ok-a" "dead-b"], 2, write)        => ErrQuorumNotReached
//	WriteQuorum(cancelled ctx, rec, ["ok-a"], 1, write)            => context.Canceled
func WriteQuorum(ctx context.Context, record string, replicas []string, quorum int, write func(context.Context, string, string) error) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
