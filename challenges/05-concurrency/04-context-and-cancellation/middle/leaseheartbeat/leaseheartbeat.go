// Package leaseheartbeat — Gopher Workplace challenge.
package leaseheartbeat

import (
	"context"
	"errors"
)

// ErrLeaseLost reports that this replica is no longer the leader: the lease in
// the coordination store could not be renewed.
var ErrLeaseLost = errors.New("lease lost")

// Renew extends this replica's leadership lease by one term.
type Renew func(ctx context.Context) error

// Work processes one batch of leader-only work. It reports done=true when there
// is nothing left to do.
type Work func(ctx context.Context) (done bool, err error)

// RunLeaderLoop does leader-only work for as long as this replica holds the
// lease. Every batch is preceded by a renewal, and a failed renewal cancels the
// leader context *with a cause*, so every layer underneath stops for a reason
// it can report rather than for a bare "context canceled".
//
// It returns the number of batches completed and why the loop stopped:
// nil when the work ran out, an error wrapping ErrLeaseLost when leadership
// was lost, the work's own error, or the reason the caller's context ended.
//
// Examples:
//
//	RunLeaderLoop(ctx, renew, work with 3 batches)          => 3, nil
//	RunLeaderLoop(ctx, renew that fails on term 2, work)    => 1, ErrLeaseLost
//	RunLeaderLoop(cancelled ctx, renew, work)               => 0, context.Canceled
func RunLeaderLoop(ctx context.Context, renew Renew, work Work) (int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
