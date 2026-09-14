# Sleep Cancel

## Intuition

`time.Sleep` parks the goroutine with nothing else to watch. There is no channel to select on, no way to wake it early, and checking `ctx.Err()` afterwards reports the truth several seconds too late — the answer is right, the timing is useless.

The fix is to express the wait as something the goroutine can *race*: a timer's channel against `ctx.Done()`. Whichever fires first wins, so an uninterrupted backoff still waits its full duration, and a cancelled one returns at once with the reason.

`defer timer.Stop()` matters at fleet scale. When the context wins, the timer would otherwise stay armed until its original duration elapsed — 500 workers × one live timer each, all firing into nothing.

## Approach

1. Create a timer for `d` and defer stopping it.
2. `select` on `timer.C` and `ctx.Done()`.
3. Return `nil` for the timer arm and `ctx.Err()` for the context arm.

## Solution

```go
timer := time.NewTimer(d)
defer timer.Stop()

select {
case <-timer.C:
	return nil
case <-ctx.Done():
	return ctx.Err()
}
```

## Walkthrough

- `TestBackoffWaitsTheFullDuration` passes with the bug and guards against the lazy "fix" of not waiting at all.
- `TestBackoffOnAnAlreadyDoneContext` is the cheapest discriminator: the context is finished before the call, and the buggy version still sleeps.
- `TestCancelInterruptsALongBackoff` measures the reaction time from the cancel, not from the call, so it fails on latency rather than on total duration.
- `TestFleetDrainsPromptly` is the scale form — 500 workers, one shutdown — and the goroutine settle proves they actually exited.
- `TestDeadlineEndsTheBackoff` covers deadlines as well as explicit cancels, so the error identity is checked in both directions.
- Every wait in the tests is bounded, because the failure mode of the bug is precisely "waits too long".

## Pitfalls

- `time.Sleep` on any path that must respond to cancellation — the defect here.
- `case <-time.After(d)` instead of a timer: correct behaviour, but the timer cannot be stopped, so a cancelled backoff leaves it armed for the full duration.
- Sleeping in small increments and polling `ctx.Err()`: interruptible to within one increment, and it burns wake-ups across the fleet.
- Returning `nil` on the context arm: the caller then cannot tell a completed backoff from an abandoned one.
