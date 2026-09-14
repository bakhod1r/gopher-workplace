# The Walk That Outlived Its Caller

## Intuition

A context check is a sample, not a subscription. `ctx.Err()` answers "has the caller
given up *right now*" — and the answer goes stale the instant you stop looking. The
buggy chain looks once, at the top of `Handle`, before any handler has run. At that
moment the caller is of course still waiting; nothing has taken any time yet. Every
deadline that fires afterwards fires into a walk that has stopped watching.

The second half of the intuition is where the check *can* go. Go has no preemption for
this: a handler that sleeps 60 ms without consulting its context will sleep 60 ms, and
nothing the chain does can shorten it. So the finest cancellation granularity available
is one handler — and to get it, the chain has to re-sample the context at every hop.
The check belongs at the top of the loop body, where it is an invariant of the walk
rather than a precondition of it.

That granularity is precisely what the contract promises: "a cancelled caller must not
pay for the rest of the chain — at most the handler already running."

## Approach

1. Notice the check is outside the loop, so it is evaluated once, before any time has
   passed.
2. Notice that the handlers ignore `ctx` themselves — the doc comment says so — so the
   chain is the only place the deadline can be observed.
3. Move the `ctx.Err()` check to the top of the loop body, after the nil skip, so every
   hop re-samples it.
4. Keep returning `ctx.Err()` (not `nil`) so the caller learns why the walk stopped.

## Solution

```go
func (c *Chain) Handle(ctx context.Context, req Request) (Response, bool, error) {
	for _, h := range c.handlers {
		if h == nil {
			continue
		}

		if err := ctx.Err(); err != nil {
			return Response{}, false, err
		}

		resp, ok, err := h.Handle(ctx, req)
		if err != nil {
			return Response{}, false, err
		}
		if ok {
			return resp, true, nil
		}
	}

	return Response{}, false, nil
}
```

Note that this still covers the already-cancelled case: the first iteration's check
runs before the first handler, so no handler is entered — the pre-loop check was never
buying anything the in-loop check does not already give.

## Walkthrough

`TestCancelDuringTheWalkStopsTheChain` is the dial. Eight handlers sleep 60 ms each and
decline; the caller's context has a 90 ms timeout. With the fix, handler 0 runs
(0–60 ms), handler 1 runs (60–120 ms), and at the top of iteration 2 — at ~120 ms —
`ctx.Err()` is `context.DeadlineExceeded` and the walk returns. Measured against a
260 ms ceiling.

With the bug the walk never looks again: all eight handlers run and `Handle` returns at
**487 ms** (measured) with a `nil` error, having reported "nobody claimed it" to a
caller that stopped listening 400 ms earlier. The test fails on both counts — the error
is `nil` instead of `DeadlineExceeded`, and the elapsed time blows the ceiling — and
the failure message names how many of the eight handlers ran.

`TestLiveContextRunsTheWholeChain` guards the over-correction: a chain that bails out on
anything other than a real `ctx.Err()` would cut a healthy walk short.
`TestCancellationDoesNotPreemptAClaim` guards the other side — a request claimed while
the context is live is answered normally, with no error.

## Pitfalls

- Checking the context *after* calling the handler instead of before: the wasted call
  has already happened, which is the entire cost being measured.
- Adding a `select { case <-ctx.Done(): ... default: }` and forgetting the `default`,
  which blocks the walk forever on a context that is never cancelled.
- Returning `(Response{}, false, nil)` on cancellation — the caller cannot distinguish
  "no rail wanted it" from "we stopped trying", and a retry loop will happily re-submit
  a payment.
- Trying to enforce the deadline by running each handler in a goroutine with a timeout:
  the handler keeps running anyway (nothing preempts it), so the resource is still
  consumed and now leaks a goroutine per hop.
- Checking `ctx.Done()` only every N handlers to "save the syscall" — `ctx.Err()` is an
  atomic load plus a mutex-free fast path, orders of magnitude cheaper than the
  60 ms handler it guards.
- Placing the check before the `h == nil` skip, so a chain padded with nil entries
  changes how often cancellation is observed.
