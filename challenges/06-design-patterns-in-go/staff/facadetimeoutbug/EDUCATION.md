# The Budget Nobody Enforced

## Intuition

`context.WithCancel(ctx)` and `context.WithTimeout(ctx, d)` return the same pair
and are used identically at the call site. The difference is that one of them
carries a timer and the other does not. `WithCancel` produces a child that ends
only when someone calls `cancel` — or when the parent ends. So the wedged
subsystem is not running unbounded; it is running to the *caller's* bound, which
is precisely the bound the per-subsystem budget existed to avoid.

The tell is that `g.perCall` is stored, documented, and never read. A field the
constructor takes and the method ignores is dead configuration, and dead
configuration is the most reassuring kind of bug: every dashboard says the budget
is 100 ms, and it is, in the struct.

## Approach

1. Notice `perCall` is unused in `Run`.
2. Replace the cancel-only child with a timeout child of the same parent.
3. Check the caller-deadline test still passes — it does, for free, because a
   derived context ends at the *earlier* of the two deadlines.

## Solution

```go
callCtx, cancel := context.WithTimeout(ctx, g.perCall)
```

## Walkthrough

`auth` answers in 5 ms and its `cancel()` releases the timer. `quota` is given a
child context that fires 100 ms later; its `<-ctx.Done()` unblocks, it returns
`context.DeadlineExceeded`, and the loop wraps that as
`facadetimeoutbug: quota: context deadline exceeded`. `audit` — queued behind the
wedged subsystem, and the reason serialised gateways collapse — gets its own fresh
100 ms budget from the still-healthy parent and answers normally. Measured: 5.001 s
before, 111 ms after, against a 400 ms ceiling.

The caller-deadline test needs no extra code. `context.WithTimeout(ctx, 10*time.Second)`
on a parent that expires in 50 ms yields a child that expires in 50 ms: derivation
takes the minimum, always. That is why a per-call budget can be generous without
ever letting a subsystem outlive the request.

Note that `cancel()` is called at the end of each iteration rather than deferred.
`defer` inside a loop queues every cancel until `Run` returns, holding one live
timer per subsystem for the whole call — harmless here, a real leak in a gateway
with hundreds of dependencies.

## Pitfalls

- `context.WithDeadline(ctx, time.Now().Add(g.perCall))` computed once *before*
  the loop: that is a budget for the whole call, not per subsystem, and the last
  subsystem gets nothing.
- `time.After(g.perCall)` in a `select` alongside the call: `Run` returns on time,
  but the subsystem goroutine is still running, still holding its connection.
  Abandoning work is not the same as cancelling it.
- Dropping `cancel()` after switching to `WithTimeout` — `go vet`'s lostcancel
  check catches it, and the timer lives until the parent dies.
- Treating the overrun as the subsystem's own failure and returning a bespoke
  `errors.New("timeout")`, breaking `errors.Is(err, context.DeadlineExceeded)`.
- Aborting the remaining subsystems on the first timeout: one degraded panel
  becomes a wholly failed request.
- Passing `context.Background()` to each subsystem to "isolate" them, which
  isolates them from the caller's cancellation too — the same outage, inverted.
- Assuming the subsystem enforces its own timeout. Some do; the facade cannot
  assume it, and a subsystem that respects `ctx` is the only one a budget reaches.
