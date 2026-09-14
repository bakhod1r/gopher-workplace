# Cond Queue

## Intuition

`Cond.Wait` atomically releases the mutex and parks the goroutine. When it returns, it has re-acquired the mutex — and that is *all* it promises. It does not promise that the condition you waited for is true now, only that somebody signalled at some point.

With `Broadcast`, that gap is not theoretical. One ticket is released, all 64 waiters wake, all 64 re-acquire the mutex in turn, and with `if` each of them walks straight past the check it already performed and decrements `available`. The counter goes to -63: 64 workers believe they hold a ticket, and 63 of those tickets never existed.

The rule is mechanical and has no exceptions: a `Wait` belongs inside a `for` loop over the condition. The loop is what turns "you were woken" into "the thing you needed is true".

## Approach

1. Change `if` to `for`.
2. Every wake re-evaluates `b.available == 0` under the re-acquired lock.
3. A worker that finds nothing simply parks again.

## Solution

```go
for b.available == 0 {
	b.released.Wait()
}
```

## Walkthrough

- `TestTakeConsumesReleasedTickets` passes with the bug — nobody ever waits, so the difference between `if` and `for` never materialises.
- `TestBurstReleaseWakesEverybody` is the discriminator: it waits until all 64 workers are parked, releases exactly one ticket, and then *sleeps* before asserting, giving the buggy version every chance to expose itself.
- The `Overdrawn` flag records the invariant break at the moment it happens, inside the lock, rather than inferring it afterwards.
- The test then releases the remaining tickets and settles the goroutine count, so a "fix" that leaves workers parked forever also fails.
- The load test uses uneven bursts — sometimes more tickets than sleepers, sometimes fewer — which is where an `if` occasionally looks correct and a `for` always is.

## Pitfalls

- `if` instead of `for` around `Wait` — the defect here, and the single most common `sync.Cond` bug.
- Using `Signal` to avoid the herd: fewer wake-ups, same defect; a signalled waiter can still find the state changed by a third goroutine.
- Checking the condition before `Wait` but not after: identical to `if`.
- Broadcasting without holding the lock is fine (as `Release` does here), but *reading or writing the condition* outside it is not.
