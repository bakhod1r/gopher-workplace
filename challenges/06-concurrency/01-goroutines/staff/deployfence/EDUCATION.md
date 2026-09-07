# Deploy Fence

## Intuition

A `WaitGroup` is a counter, and `Wait` returns the moment it reads zero. The counter has to stay raised for exactly as long as the work is outstanding — not one statement less.

The planted defect calls `Done` as the goroutine's *first* statement, with a comment that makes it sound careful: a panicking step can then never strand the fence. It cannot, because there is no fence left. Every goroutine drops the counter before touching the work, `Wait` sees zero almost immediately, and `Run` returns with the entire wave still queued.

`defer` is the thing that was actually wanted. It gives the same panic-safety while keeping the counter raised for the whole body.

## Approach

1. Keep `Add` in the loop, in the goroutine that owns the loop — it is already correct.
2. Lower the counter with `defer f.wg.Done()`, so it runs when the body ends, panic or not.
3. `Wait` then reads zero only once every step has genuinely finished.

## Solution

```go
for _, step := range steps {
	f.wg.Add(1)
	go func() {
		defer f.wg.Done()
		step()
		f.done.Add(1)
	}()
}
f.wg.Wait()
```

## Walkthrough

- `TestRunWaitsForEveryStep` covers the shape, including the empty wave, where the bug is invisible.
- `TestSlowStepsAreStillFenced` is the discriminator: with a millisecond of work per step, the buggy fence returns with `ran` at or near zero.
- The 50_000-step test repeats four rounds — the failure is scheduler-dependent, and repetition converts a flaky miss into a reliable one.
- The goroutine settle at the end proves the fix waited rather than merely counted: a wave that is truly drained leaves nothing running.

## Pitfalls

- Calling `Done` at the top of the goroutine for "panic safety" — the defect here; `defer` is the tool for that.
- `wg.Add(1)` inside the goroutine: the mirror-image mistake, and `go vet` catches that one.
- `wg.Add(len(steps))` before the loop is correct, but only if every path calls `Done` exactly once; `defer` is what makes that true when a step panics.
- Counting completions with a plain `int` instead of `atomic.Int64`: that is a data race even after the fence is fixed.
- Treating `atomic.Int64` reaching *n* as a substitute for `Wait`: the last step increments the counter *before* its deferred cleanup runs.
