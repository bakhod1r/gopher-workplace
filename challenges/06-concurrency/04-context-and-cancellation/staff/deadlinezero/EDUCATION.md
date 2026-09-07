# Deadline Zero

## Intuition

`ctx.Deadline()` returns `(time.Time, bool)`, and the bool is not decoration: it says whether a deadline exists. When it does not, the returned time is the zero `time.Time` — January 1, year 1 — so `time.Until(deadline)` is a negative duration of roughly two thousand years.

Written as `deadline, _ := ctx.Deadline()`, that flows straight into the `remaining <= 0` branch and every deadline-less caller is told it has no budget. Batch jobs, cron tasks, admin CLIs and the test harness all refuse to do anything, and the failure looks like a timeout that no timer ever set.

"No deadline" and "expired" are opposite states that happen to produce similar-looking numbers. The `ok` value is the only thing that distinguishes them, which is why discarding it is the whole defect.

## Approach

1. Keep the `ok` value from `ctx.Deadline()`.
2. Return `Fallback` when there is no deadline.
3. Otherwise compute the remaining time as before, clamped at zero.

## Solution

```go
deadline, ok := ctx.Deadline()
if !ok {
	return Fallback
}

remaining := time.Until(deadline)
if remaining <= 0 {
	return 0
}
return remaining
```

## Walkthrough

- The two deadline-carrying cases pass with the bug: when a deadline exists, `ok` is redundant.
- `TestBudgetWithoutADeadline` covers `Background`, `TODO` and a values-only context, because all three appear in real call paths and all three are refused by the buggy version.
- `TestCancellableWithoutDeadline` adds the case that surprises people: `WithCancel` gives you cancellation and no deadline at all.
- `TestNearestDeadlineWins` confirms the fix did not replace the computation with the fallback — the child's longer timeout must not win over the parent's nearer one.
- The expired case is asserted separately, so a "fix" that returns `Fallback` whenever the remaining time is negative also fails.

## Pitfalls

- `deadline, _ := ctx.Deadline()` — the defect here; the underscore is where the type system stopped helping.
- `if deadline.IsZero()` instead of the `ok`: works for the standard implementations, and relies on a detail the interface does not promise.
- Returning a negative duration instead of clamping to zero: callers that pass it to `WithTimeout` then get a context that is already expired, which may be right, but should be a deliberate decision.
- Treating the fallback as unlimited (`return 0` meaning "no limit"): zero already means "no time left" here, so the two would be indistinguishable.
