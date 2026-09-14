# Hot Select

## Intuition

A `select` with no `default` is a *wait*: the runtime parks the goroutine, registers it on every channel in the statement, and wakes it when one becomes ready. That costs nothing while idle.

Adding `default` changes the statement's meaning entirely — it becomes a poll. "If nothing is ready this instant, take the default." Wrapped in a `for`, that is a spin loop, and `runtime.Gosched()` does not soften it: yielding hands the processor back to the scheduler and immediately asks for it again. On the quiet stream in the test the loop runs ~380_000 times to apply five events.

Every functional assertion still passes, which is the point: this class of defect is invisible in output and visible only in CPU.

## Approach

1. Delete the `default` arm, and the `runtime.Gosched()` with it.
2. Let `select` park on the two real arms.
3. The `runtime` import goes with it.

## Solution

```go
select {
case v, ok := <-in:
	if !ok {
		return applied
	}
	_ = v
	applied++
case <-cancel:
	return applied
}
```

## Walkthrough

- The correctness tests — every event applied, cancel honoured — pass with the bug in place; polling is functionally equivalent, just ruinous.
- `TestIdleFollowerStaysParked` is the discriminator: five events spaced 20ms apart, so the follower spends almost all of its life idle. `Loops()` makes the cost observable and the assertion deterministic instead of timing-sensitive.
- The bound `4*events+16` is generous — a parked follower wakes about `events+1` times — so it fails only on genuine spinning, never on scheduler noise.
- The goroutine settle confirms the follower actually returned rather than being left mid-poll.

## Pitfalls

- `default:` in a receive loop — the defect here, and the most common way to turn a wait into a spin.
- Replacing `Gosched` with `time.Sleep(time.Millisecond)`: cheaper, still polling, and it adds latency to every event.
- Adding a ticker arm "to stay responsive": there is nothing to stay responsive *to*; the channels already wake you.
- Keeping `default` and calling it non-blocking I/O: `select` without `default` blocks the goroutine, not the thread — the runtime reuses that thread for other work.
