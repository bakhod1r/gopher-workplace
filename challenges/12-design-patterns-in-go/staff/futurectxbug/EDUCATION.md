# Waiters That Never Leave

## The bug

`Get` accepts a context and never looks at it:

```go
func (f *Future) Get(ctx context.Context) (string, error) {
	<-f.done
	return f.val, f.err
}
```

The receive blocks until the future resolves. If it never resolves — the upstream
died, the producer goroutine returned early, the promise was dropped — the caller
is parked forever, holding its goroutine stack and everything that stack
references.

## Why it looks correct

The signature is the honest part of the API: it takes a context, so every caller
passes theirs, and every reviewer reading the *call site* sees a cancellable wait.
The lie is one level down.

It also behaves perfectly in every test where the future resolves — which is every
test somebody writes when they are testing a future. The failure needs a future
that is never resolved, and that state is not something you construct on purpose;
it happens when a producer crashes or a connection drops.

`First` inherits the same flaw and demonstrates why it compounds: it starts one
goroutine per future, each of which calls `Get`. Every future that never resolves
leaves a goroutine parked for the life of the process, and `First` is exactly the
helper you use when you *expect* some of them to lose.

The symptom is also easy to misread. The client sees its timeout — the HTTP layer
returned — so the incident looks like an upstream latency problem, not a leak.
Only the goroutine graph says otherwise, and it says it hours later.

## The fix

Wait on both channels:

```go
func (f *Future) Get(ctx context.Context) (string, error) {
	select {
	case <-f.done:
		return f.val, f.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
```

A resolved future has a closed `done`, so the first case is ready immediately and
`Get` still returns the value even when the context is also done — `select` picks
randomly among ready cases, so the only guarantee that matters is: it returns.

Nothing about the future changes. Cancelling a wait does not cancel the work; it
releases *this* waiter, which is the correct scope for a per-caller context.

## Walkthrough

`TestAbandonedWaitersDoNotLeak` is the dial. Two hundred goroutines wait on a
future nobody will ever resolve, each with a 10ms deadline. With the fix they all
return and `NumGoroutine` comes back to its baseline. With the bug the
`WaitGroup` never completes and the test fails on its 5-second guard — the same
way the service never comes back down.

The test allows slack and retries the count, because goroutine accounting is not
instantaneous; a leak assertion that demands an exact number is a flaky test, and
a flaky leak test gets deleted.

`TestCancellingOneWaiterDoesNotDisturbTheOthers` pins the scope. One waiter's
cancellation must not resolve the future, close `done`, or otherwise affect the
patient waiter, which still receives `"value"` when the resolution finally lands.

`TestResolutionWinsOverALiveContext` covers the ordinary path — a live context
must not stop `Get` from returning the resolved value — and guards against a fix
that checks `ctx.Err()` first and bails out on a context that has merely *expired
since* the future resolved.

## Pitfalls

- Checking `ctx.Err() != nil` before the receive and returning: it handles an
  already-cancelled context and still parks forever on one cancelled a
  microsecond later.
- Adding `case <-time.After(d)` instead of `ctx.Done()`: an arbitrary timeout that
  ignores the caller's actual deadline, plus a timer per call.
- Returning `f.val, ctx.Err()` on the cancelled path — the value is not yet
  defined; reading it while a resolver may be writing it is also a data race.
- Cancelling the *future* when one waiter gives up: other waiters and other
  requests still want that result.
- Spawning a goroutine inside `Get` to watch the context — that is one extra
  goroutine per call, and it leaks in exactly the case you are trying to fix.
- Believing an HTTP-layer timeout bounds anything below it. It bounds the
  response, not the goroutine.
