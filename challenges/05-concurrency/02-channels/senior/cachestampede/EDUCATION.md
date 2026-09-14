# Cache Warm Pass

## Intuition

`defer close(out)` protects everything *after* the line it appears on. An early return above it looks like it inherits the cleanup, but the defer was never registered on that path — so the channel silently outlives the goroutine that owned it.

## Approach

1. Trace the empty-keys path: it returns before the `defer` line runs.
2. Nothing else in the program can close `out`.
3. Close it explicitly on that path before returning.

## Solution

```go
	go func() {
		if len(keys) == 0 {
			// CHANGE CODE BELOW THIS LINE
			close(out)
			return
			// CHANGE CODE ABOVE THIS LINE
		}
		defer close(out)
		...
	}()
```

## Walkthrough

With keys present, the `defer` is registered and the pass ends correctly — which is why this bug survives every normal test. With an empty list the goroutine returns immediately, `out` is never closed, and the caller's `range` waits on a channel with no sender left alive. It is not a deadlock the runtime can detect, because other goroutines are still runnable; the startup path simply stops.

## Pitfalls

- Moving `defer close(out)` above the guard — correct here, and worth noticing it is the *smaller* change.
- Returning a nil channel for the empty case: ranging over nil blocks forever, which is the same hang with a different cause.
- Closing `out` from the caller when it "looks done": the warming goroutine may still be sending.
- Special-casing the empty list before starting the goroutine and returning a closed channel — fine, but it duplicates the ownership rule in two places.
