# Batch Flush

## Intuition

Every arm of a `select` is evaluated each time the statement runs. `case <-time.After(every)` therefore does not mean "20ms since the last flush" — it means "a fresh 20ms timer, starting now, discarded the moment any other arm wins".

With records arriving every 2ms, the input arm wins, the loop goes round, and a brand-new timer starts from zero. The deadline never arrives. Records sit in the batch until the stream closes, which is exactly the traffic pattern the interval existed to protect: steady, and too thin to fill a batch. As a bonus, each discarded timer stays alive in the runtime until it fires.

The bound has to live *outside* the loop, in a timer that is restarted only when it is deliberately consumed.

## Approach

1. Create one `time.Timer` before the loop and `defer timer.Stop()`.
2. Select on `timer.C` instead of a fresh `time.After`.
3. After flushing on the timer arm, `Reset(every)` to start the next window.

## Solution

```go
timer := time.NewTimer(every)
defer timer.Stop()

for {
	select {
	case v, ok := <-in:
		if !ok {
			flush()
			return
		}
		batch = append(batch, v)
		if len(batch) == size {
			flush()
		}
	case <-timer.C:
		flush()
		timer.Reset(every)
	}
}
```

## Walkthrough

- The size-driven cases use `every = time.Hour`, so they pass either way — the defect is invisible whenever batches fill on their own.
- `TestSteadyTrafficStillMeetsTheLatencyBound` is the discriminator: 100 records at 2ms against a 20ms interval and a batch size of 1_000 that can never be reached. The fixed version emits ~10 batches; the buggy one emits exactly 1, at close.
- The assertion is `< 3` rather than an exact count: the intent is to distinguish "the interval works" from "the interval never fires", not to pin scheduler timing.
- Order and completeness are re-checked in the same test, so a fix that flushes aggressively but drops or reorders records is still caught.

## Pitfalls

- `time.After` inside a loop — the defect here, and a slow leak of live timers as well.
- Resetting the timer on the *input* arm too: that is a different policy (idle timeout), and under steady traffic it starves exactly like the bug.
- Draining `timer.C` before `Reset` in this shape: unnecessary, because the channel was just received from — but required if you reset a timer that may not have fired.
- Flushing an empty batch on every tick: harmless-looking, and it floods the writer with empty work; the `len(batch) > 0` guard in `flush` prevents it.
