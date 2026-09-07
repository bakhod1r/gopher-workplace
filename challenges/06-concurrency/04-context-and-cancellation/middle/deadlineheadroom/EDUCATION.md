# Keep Headroom When Forwarding a Deadline

## Intuition

A deadline is a budget that gets spent as it is passed down a call chain, and every hop takes a cut. If nobody takes a cut, the leaf service finishes at exactly T and its answer arrives at its caller at T+ε — too late, at every level, all the way back. The chain does the full amount of work and returns nothing. Reserving headroom is what makes the *reply* fit inside the budget, not just the request.

Once you have the arithmetic in front of you, the second decision falls out: if the remaining time is already less than your own headroom, the downstream call cannot possibly help. Refusing it immediately frees a connection, spares the downstream service a query it will abandon, and gives the caller a precise error instead of a timeout.

## Approach

1. Guard on `ctx.Err()`.
2. `deadline, ok := ctx.Deadline()`; if `!ok`, just `return call(ctx)`.
3. `if time.Until(deadline) <= headroom { return "", ErrInsufficientDeadline }`.
4. `callCtx, cancel := context.WithDeadline(ctx, deadline.Add(-headroom))`; `defer cancel()`.
5. `return call(callCtx)`.

## Solution

```go
import (
	"context"
	"errors"
	"time"
)

// CallDownstream issues the outbound RPC to the next service in the chain.
type CallDownstream func(ctx context.Context) (string, error)

// ErrInsufficientDeadline reports that the inbound deadline leaves less time
// than the headroom this service needs to serialise and return its own answer,
// so the downstream call is refused instead of started.
var ErrInsufficientDeadline = errors.New("not enough time left for the downstream call")

// CallWithHeadroom forwards a request to the next service in the chain while
// keeping a slice of the inbound deadline for itself. A service that hands its
// entire remaining budget to the downstream call has none left to serialise the
// response, so the caller times out on a reply that was already computed —
// wasted work at every hop.
//
// A request with no inbound deadline is forwarded unchanged: there is no budget
// to divide. A request whose remaining time is already inside the headroom
// fails fast with ErrInsufficientDeadline and never touches the network.
//
// Examples:
//
//	CallWithHeadroom(ctx with 1s left, 100ms, call) => the reply (call gets ~900ms)
//	CallWithHeadroom(ctx with no deadline, 100ms, call) => the reply (no deadline added)
//	CallWithHeadroom(ctx with 50ms left, 100ms, call)   => "", ErrInsufficientDeadline
func CallWithHeadroom(ctx context.Context, headroom time.Duration, call CallDownstream) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		return call(ctx)
	}

	if time.Until(deadline) <= headroom {
		return "", ErrInsufficientDeadline
	}

	callCtx, cancel := context.WithDeadline(ctx, deadline.Add(-headroom))
	defer cancel()

	return call(callCtx)
}
```

## Walkthrough

- **Normal hop.** The downstream context's deadline is exactly the inbound deadline minus the headroom — the test compares the absolute times, so the assertion holds regardless of how long the test itself took to get there. That is the reason to do the arithmetic on `deadline` rather than on a freshly measured "remaining" duration.
- **Zero headroom.** Legal, and it degrades to forwarding the inbound deadline unchanged: `deadline.Add(0)` is `deadline`, and `WithDeadline` with the parent's own deadline is a no-op ceiling.
- **No inbound deadline.** Nothing to divide, so `ctx` goes down untouched. Inventing a deadline here would silently impose a policy the caller never asked for; and note the downstream context has no deadline, which the test checks.
- **Headroom exceeds what is left.** Fail fast with a domain error. The caller learns something actionable ("your deadline was too tight") instead of a generic timeout.
- **Dead inbound context.** `ctx.Err()` catches both the cancelled and the already-expired cases before any arithmetic; `time.Until` on an expired deadline is negative, which the headroom check would also catch, but the explicit guard reports the *real* reason.

## Pitfalls

- `context.WithTimeout(ctx, time.Until(deadline)-headroom)` recomputed after other work: correct in principle, but you are re-measuring the clock and drifting from the inbound deadline. Prefer absolute time.
- Forwarding `ctx` unchanged on every request "because the deadline already propagates": true, and that is exactly the no-headroom bug — every hop then races its own caller.
- Treating "no deadline" as an error, or substituting a default. That is a policy decision belonging to the edge, not to a middle hop.
- Skipping `defer cancel()` because the context has a deadline anyway. The timer stays armed until the deadline passes, holding memory for a call that already returned — and `go vet` flags it.
- Comparing `time.Until(deadline) < headroom` with `<` instead of `<=` and then deriving a zero-length deadline: an already-expired context handed downstream is a guaranteed wasted round trip.
