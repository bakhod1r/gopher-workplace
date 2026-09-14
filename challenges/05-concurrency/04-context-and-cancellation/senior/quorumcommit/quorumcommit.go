// Package quorumcommit — Gopher Workplace challenge.
package quorumcommit

import (
	"context"
	"errors"
	"time"
)

// Replica applies the commit on one replica of the log.
type Replica func(ctx context.Context, index int) error

// Errors reported by CommitQuorum.
var (
	ErrNoReplicas = errors.New("no replicas configured")
	ErrQuorumLost = errors.New("quorum not reached")
)

// CommitQuorum applies a write to replicas one at a time until a majority has
// acknowledged it. Each replica gets its own perReplica sub-deadline so one
// wedged follower cannot eat the whole commit budget, and the remaining
// replicas must still be reachable after that sub-deadline is released.
//
// Examples:
//
//	CommitQuorum(ctx, 3 healthy replicas, time.Second) => 2, nil
//	CommitQuorum(ctx, nil, time.Second)                => 0, ErrNoReplicas
//	CommitQuorum(ctx, 3 replicas, 2 down, time.Second) => 1, ErrQuorumLost
func CommitQuorum(ctx context.Context, replicas []Replica, perReplica time.Duration) (int, error) {
	if len(replicas) == 0 {
		return 0, ErrNoReplicas
	}
	quorum := len(replicas)/2 + 1
	acks := 0

	for i, replica := range replicas {
		if err := ctx.Err(); err != nil {
			return acks, err
		}
		// CHANGE CODE BELOW THIS LINE
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, perReplica)
		err := replica(ctx, i)
		// CHANGE CODE ABOVE THIS LINE
		cancel()

		if err == nil {
			acks++
			if acks >= quorum {
				return acks, nil
			}
		}
	}
	return acks, ErrQuorumLost
}
