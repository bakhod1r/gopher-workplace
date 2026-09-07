# Deadline Split

## Intuition

Two expressions that look like the same algebra are not:

```
(remaining − reserve) / steps      // reserve held back once
remaining/steps − reserve          // reserve charged to every step
```

They coincide only at `steps == 1`. At four steps the buggy form charges the reserve four times, and with a tight budget it goes *negative* — `25ms − 50ms = −25ms`.

`time.Duration` is a signed integer, so nothing complains. `context.WithTimeout(parent, -25*time.Millisecond)` is legal and returns a context whose deadline is in the past: it is born cancelled, `Err()` is `DeadlineExceeded` before the step begins, and the pipeline reports a timeout for work it never started. Debugging that from the outside is miserable, because the step that "timed out" never ran.

## Approach

1. Subtract the reserve once from the remaining time.
2. If nothing is left, return `ErrNoBudget` — the caller can shed load or fail fast with an honest reason.
3. Divide the usable remainder by the number of steps.
4. Keep the final positivity check: integer division of a small usable remainder across many steps can still floor to zero.

## Solution

```go
func StepBudget(remaining time.Duration, steps int, reserve time.Duration) (time.Duration, error) {
	if steps <= 0 {
		return 0, ErrNoBudget
	}
	usable := remaining - reserve
	if usable <= 0 {
		return 0, ErrNoBudget
	}
	per := usable / time.Duration(steps)
	if per <= 0 {
		return 0, ErrNoBudget
	}
	return per, nil
}
```

## Walkthrough

- `plenty_of_room` passes with the bug (`1s/4 − 100ms = 150ms` is positive) — it is simply the wrong number, and only the exact expectation catches it.
- `reserve_taken_once` is the discriminator: correct arithmetic yields 12.5ms, the buggy form yields −25ms.
- `tight_but_usable` pins the boundary: 60ms with a 50ms reserve across 5 steps still leaves a usable 2ms per step, so the function must not give up early.
- `live_child_from_tight_parent` shows the consequence in context terms: with the bug, `ctx.Err()` is already `DeadlineExceeded` at the moment the step receives it.
- The pressure test derives and cancels 100_000 step contexts, asserting each is live on delivery, ends as `context.Canceled`, and that the timer goroutines drain back to baseline.

## Pitfalls

- Clamping a negative budget to zero: `WithTimeout(parent, 0)` is still born expired.
- Returning the negative duration and "letting the caller check" — every caller then repeats the same guard.
- Recomputing `time.Until(deadline)` per step without re-checking for exhaustion, which walks into the same underflow later in the pipeline.
- Testing only with generous deadlines, where both orderings return something positive and the bug hides.
