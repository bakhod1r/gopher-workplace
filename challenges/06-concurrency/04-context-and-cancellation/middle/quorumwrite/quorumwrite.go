// Package quorumwrite — Gopher Workplace challenge.
package quorumwrite

import (
	"context"
	"errors"
)

// WriteReplica commits the record to one storage replica.
type WriteReplica func(ctx context.Context, replica string) error

var (
	// ErrQuorumUnreachable reports a quorum larger than the replica set: the
	// write could never have succeeded and is refused before it starts.
	ErrQuorumUnreachable = errors.New("quorum larger than replica set")
	// ErrNoQuorum reports that too few replicas acknowledged the write.
	ErrNoQuorum = errors.New("write did not reach quorum")
)

// WriteWithQuorum commits a record to every replica at once but only waits for
// as many acknowledgements as the durability policy requires. The moment the
// quorum is reached the shared context is cancelled, so the stragglers stop
// blocking on a write whose outcome is already decided — they will catch up
// through replication.
//
// It returns the number of acknowledgements collected. A write that cannot
// reach quorum returns ErrNoQuorum after every replica has reported, and a
// finished caller context returns ctx.Err() with nothing written.
//
// Examples:
//
//	WriteWithQuorum(ctx, [a, b, c], 2, write)          => 2, nil
//	WriteWithQuorum(ctx, [a, b, c], 2, write failing on b and c) => 1, ErrNoQuorum
//	WriteWithQuorum(ctx, [a, b], 3, write)             => 0, ErrQuorumUnreachable
func WriteWithQuorum(ctx context.Context, replicas []string, quorum int, write WriteReplica) (int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
