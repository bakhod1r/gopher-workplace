# Cancel Cascade

## Intuition

Registration order encodes dependencies: a component can only start once the things it needs are already up, so "registered later" means "depends on what came before". Teardown has to respect that in reverse — which is exactly the discipline `defer` gives you inside a function, applied here to a list built at runtime.

Iterating forwards tears the foundations out first. The exporter goes, then the pool, and the writer is finally asked to flush through a pool that is already closed. Nothing panics; the buffered writes are simply lost, and the log line blames the writer for a mistake made by the shutdown order.

The rest of the function is already right, and worth noticing: taking the slice under the lock and clearing the field means steps run without the lock held and may register further cleanups safely.

## Approach

1. Walk the detached slice from the end to the beginning.
2. Call each step in turn.

## Solution

```go
// Unwind: last registered, first closed.
for i := len(steps) - 1; i >= 0; i-- {
	steps[i]()
}
```

## Walkthrough

- `TestShutdownRunsEveryStep` passes with the bug: completeness and clearing the stack were never affected.
- `TestShutdownIsReverseOfStartup` is the discriminator, and its message names the consequence — writes flushed into a closed pool.
- `TestDeepStackUnwindsInOrder` checks 1_000 steps position by position, so a partial or off-by-one reversal fails.
- `TestSecondShutdownIsHarmless` relies on the detach-and-clear that is already in the code.
- `TestStepsRegisteredDuringShutdownStillRun` covers a component that registers a final cleanup while closing — possible only because the steps run *after* the lock is released.

## Pitfalls

- Tearing down in registration order — the defect here.
- Reversing the slice in place: it mutates a slice the caller could still hold a reference to; indexing backwards costs nothing.
- Running the steps while holding the mutex: a step that calls `Push` (or `Len`) then deadlocks.
- Running steps concurrently to "speed up shutdown": that discards the ordering the stack exists to provide.
