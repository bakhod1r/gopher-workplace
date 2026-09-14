# One Lookup at a Time

## The bug

`Lookup` — the read path — takes the **write** lock:

```go
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.Lock()          // exclusive
	defer r.mu.Unlock()
	…
}
```

`sync.RWMutex.Lock` excludes everyone: other writers *and* every other reader. So
every request in the process queues on one mutex to do a map read that takes tens
of nanoseconds. `Len` and `Names` correctly use `RLock`; only the hottest path
does not.

## Why it looks correct

It is correct — that is the difficulty. Every value the function returns is right,
every test that asserts a *result* passes, and `-race` is silent, because taking
too strong a lock is always safe. Only throughput knows.

`Lock`/`Unlock` is also what muscle memory types. `RWMutex` embeds the same two
method names as `Mutex`, so a read path written (or refactored) by someone
thinking "I need the lock" gets the exclusive one and looks identical at a glance.
Code review sees a locked map access and moves on.

And it hides in small deployments. With four cores and modest traffic the queue
never forms. It appears as "we added cores and throughput did not move" — an
observation that usually sends people looking at the database.

## The fix

Take the read lock:

```go
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if fn := r.lookupHook(); fn != nil {
		fn()
	}
	c, ok := r.codecs[name]
	return c, ok
}
```

Nothing else changes. Readers now share; `Register` and `Unregister` still take
`Lock` and still exclude everybody, so the map is never read while it is being
written.

Note that the hook is fetched under its own small mutex rather than under
`r.mu` — a hook installed while lookups run must not require the registry's write
lock, or the instrumentation would reintroduce the serialisation it is there to
measure.

## Walkthrough

`TestLookupsRunConcurrently` cannot be fooled by a fast implementation, because it
does not measure time — it measures *simultaneity*. Each lookup increments a
counter inside the critical section, signals a `WaitGroup`, and then blocks until
every lookup has arrived. With `RLock`, all eight get in, the `WaitGroup` reaches
zero, the gate opens and everyone leaves: peak concurrency 8. With `Lock`, lookup
one is inside and holds the mutex; the other seven cannot even enter, the
`WaitGroup` never reaches zero, and the test times out reporting a peak of 1.

That is the shape to steal for concurrency assertions in general: hold every
participant at a barrier inside the region under test. A benchmark comparing
nanoseconds would be noisy on CI and would not say *why* it is slow.

`TestWriterStillExcludesReaders` guards the over-correction — "make everything
`RLock`". Registration mutates the map; under `RLock` that is a data race, and
`-race` would report it. The fix is asymmetric on purpose.

## Pitfalls

- Using `RLock` in `Register` or `Unregister` too, "for symmetry": concurrent map
  writes, which the runtime detects and turns into a fatal error.
- Calling `r.mu.Unlock()` after an `RLock` (or the reverse): a panic, or silent
  corruption of the lock's state.
- Recursive read locking — `RLock` inside a function already holding `RLock` — can
  deadlock when a writer is waiting between the two, because `RWMutex` blocks new
  readers once a writer queues.
- Replacing the mutex with `sync.Map` because "it is faster": different trade-offs,
  much weaker guarantees around iteration, and it does not address the fact that
  the current code asks for exclusion.
- Copying the registry by value anywhere: copying a `sync.RWMutex` is a bug `go
  vet` catches, and this is the type where somebody tries it.
- Concluding from a green test run that the concurrency is fine. Only a test that
  measures overlap can see this class of bug.
