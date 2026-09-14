# The Spin Loop Has No Way Out

## Intuition

`for { … }` with a single `return true` inside has exactly one way to terminate: the thing it is waiting for happening. Everything else — a dead producer, a cancelled request, a bug upstream — becomes an infinite loop that also refuses to give up its core.

## Approach

1. Bound the loop by the budget.
2. Yield between checks.
3. Return `false` when the budget runs out.

## Solution

```go
for i := 0; i < budget; i++ {
	f.spins.Add(1)
	if f.ready.Load() {
		return true
	}
	runtime.Gosched()
}
return false
```

## Walkthrough

The budget test is the one that hangs under the bug: nothing sets the flag, so the goroutine spins until the test's own two-second timeout fires. The yield matters for the opposite case — a setter that shares the processor with the spinner. Go's asynchronous preemption means a tight loop is no longer an outright deadlock as it was before 1.14, but it still wastes the core and delays the setter; `Gosched` makes the handover explicit.

Past a few hundred spins, blocking is cheaper than spinning: a channel receive parks the goroutine and costs nothing until the send arrives. Spin only to cover a wait measured in nanoseconds.

## Pitfalls

- Spinning on a plain `bool` instead of an atomic — a data race, and the compiler may hoist the load out of the loop entirely.
- A budget counted in iterations when the requirement is a deadline; iterations are not time, and they scale with the machine.
- `time.Sleep` inside the spin to "be polite", which turns a nanosecond wait into a millisecond one.
