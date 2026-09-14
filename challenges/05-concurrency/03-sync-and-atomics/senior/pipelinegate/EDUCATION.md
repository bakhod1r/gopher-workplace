# Pipeline Gate

## Intuition

`sync.Cond` is not a queue of promises; it is a doorbell. When `Wait` returns, all you know is that somebody rang it and you now hold the lock again. You do *not* know that your condition holds — another waiter may have consumed the resource, or the signal may have been about a different part of the state entirely.

That is why the canonical shape is a `for`, not an `if`. Here the difference is visible with one call: `Resume` legitimately broadcasts because the pause flag changed, but grants no credits. An `if` waiter treats that ring as permission and spends a credit that does not exist.

## Approach

1. Identify the full predicate the caller is waiting for: `!paused && credits > 0`.
2. Wrap `Wait` in a `for` loop over the negation of it.
3. Change nothing else — `Grant`, `Pause` and `Resume` are already correct in broadcasting on every state change.

## Solution

```go
func (g *Gate) Acquire() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.waiting.Add(1)
	for g.paused || g.credits == 0 {
		g.cond.Wait()
	}
	g.waiting.Add(-1)
	g.credits--
	return g.credits
}
```

## Walkthrough

- `TestResumeDoesNotAdmitWithoutCredits` parks three workers (confirmed through the `Waiting` gauge with a bounded spin, never a sleep), then calls `Pause` and `Resume`. With the `if`, all three wake, skip the re-check, and return −1, −2 and −3; the assertion names the exact symptom.
- After the fix the three workers go back to sleep, `Grant(3)` wakes them, and the admissions return 2, 1 and 0 — one credit each.
- `TestPauseHoldsWorkers` covers the mirror case: credits exist but the gate is shut, so `Credits()` must still read 4 while everybody is parked.
- Both concurrent tests collect results through a channel with a deadline, so a genuine lost wake-up fails with a message rather than hanging the suite.

## Pitfalls

- `if cond { Wait() }` — correct only in the special case of one waiter, one signaller and a condition that can never be un-done. That case is rarer than it looks and never survives a refactor.
- Re-checking a *different* predicate than the one the waker changed, which parks a worker forever.
- Calling `Wait` without holding `L`: it panics on the internal unlock.
- Using `Signal` in `Grant` when a burst grants several credits — one ring wakes one worker, and the rest sleep through the burst.
