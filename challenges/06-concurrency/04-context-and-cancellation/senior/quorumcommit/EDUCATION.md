# The Loop That Cancels Its Own Parent

## Intuition

Deriving a per-iteration context is right; storing it back into `ctx` is what breaks. From the second iteration on, the "parent" is the previous iteration's child — already cancelled by the `cancel()` at the end of that pass. The loop quietly poisons its own parent.

## Approach

1. Derive into a fresh variable: `replicaCtx, cancel := context.WithTimeout(ctx, perReplica)`.
2. Pass `replicaCtx` to the replica, never reassigning `ctx`.
3. Call `cancel()` right after the call so the timer dies with the iteration, not at function exit.
4. Count acknowledgements and return as soon as the majority is in.

## Solution

```go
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
	ErrNoReplicas  = errors.New("no replicas configured")
	ErrQuorumLost  = errors.New("quorum not reached")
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
		replicaCtx, cancel := context.WithTimeout(ctx, perReplica)
		err := replica(replicaCtx, i)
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
```

## Walkthrough

- `healthy_quorum` calls replica 0 with a one-hour sub-deadline; it acknowledges, and `cancel()` releases it.
- With the defect, that `cancel()` cancelled the variable now named `ctx`, so the second iteration's `ctx.Err()` check returns `context.Canceled` with one ack.
- The test sees `1, context.Canceled` instead of `2, nil`.
- Using `replicaCtx`, iteration two derives from the untouched leader context, acknowledges, reaches quorum and returns `2, nil`.

## Pitfalls

- The defect: `ctx, cancel = context.WithTimeout(ctx, perReplica)` reassigns the loop's parent, so the first `cancel()` kills the rest. Fix: derive into `replicaCtx`.
- `ctx := context.WithTimeout(...)` inside the loop body only shadows per iteration — harmless, but it hides which context is which; name it for what it is.
- `defer cancel()` inside the loop, which piles every timer up until the function returns.
- Checking `ctx.Err()` on the derived context instead of the parent, conflating a follower's timeout with the commit being abandoned.
