# A Goroutine Per Read

## The bug

`Get` starts the propagation every time it is called:

```go
func (c *Chain) Get() (string, error) {
	go c.propagate()
	return c.out.Get()
}
```

Each read spawns a goroutine that waits on the source and then applies `fn`. A
hundred reads means a hundred goroutines and a hundred `fn` calls; a read of an
already-resolved chain still spawns one, which promptly does nothing.

The `start sync.Once` field on `Chain` exists for exactly this and is never used.

## Why it looks correct

Every *value* it produces is right. `Resolve` is idempotent, so the second, third
and hundredth propagation lose the race and change nothing: `Get` always returns
the first result. Tests that assert what a chain resolves to all pass.

Lazy starting is also the right instinct. Propagating eagerly in `Then` would
start work for chains nobody ends up reading — a real cost when chains are built
speculatively. "Start it when somebody reads" is the correct policy; the bug is
that "when somebody reads" was implemented as "every time somebody reads".

The two symptoms then land in different places and rarely get connected. `fn`
running repeatedly is a correctness problem only if `fn` has side effects — a
metric, a cache write, a log line — so it looks like a duplicate-events bug in
whatever `fn` touches. The goroutines are a memory problem that correlates with
read volume, which nobody graphs.

## The fix

Start it once:

```go
func (c *Chain) Get() (string, error) {
	c.start.Do(func() { go c.propagate() })
	return c.out.Get()
}
```

The first reader starts the single propagation; everybody else — and every later
read — falls through `Do`'s fast path and blocks on `c.out`, which is one channel
receive. `sync.Once` guarantees the closure runs exactly once even when fifty
readers arrive at the same instant.

The closure does not escape `Do`, so it is stack-allocated: reading a resolved
chain stays at zero allocations, which the graded test insists on.

## Walkthrough

`TestFnRunsOnceAcrossManyReads` reads the chain 100 times and counts `fn` calls.
Under the bug the count is 100 — every read re-runs the transformation, and if
`fn` writes a metric or a cache entry, so does every read.

`TestReadsShareOnePropagation` is the goroutine dial. 300 readers block on an
unresolved chain; the live count should be the 300 readers plus one propagation.
Under the bug it is roughly 600, because each reader dragged its own propagation
goroutine along, and each of those is parked on a source that has not resolved.
Scale that to a service where reads are per-request and the source is a slow
upstream, and the goroutine count is the incident.

`TestReadingAResolvedChainDoesNotAllocate` guards the fast path. It also rules out
"fixes" that allocate per call — a mutex-protected `started` flag with a heap
closure, say, or a `context` per read.

`TestSourceErrorShortCircuits` keeps the semantics honest while you are in there:
`fn` must not run when the source failed, so the error path propagates the error
rather than transforming a zero value.

## Pitfalls

- Guarding with a plain `if !c.started { c.started = true; go … }`: a data race,
  and two readers can both start.
- Using `c.out.Done()` as the guard — false right up until the propagation
  finishes, so every concurrent reader still starts one.
- Propagating eagerly in `Then` instead: it fixes the count and starts work for
  chains nobody reads, which is the cost laziness was buying.
- Running `propagate` inline (`c.start.Do(c.propagate)`) — the first reader now
  blocks *inside* `Do`, so every other reader queues behind `Once`'s mutex instead
  of on the channel, and a cancellable reader cannot leave.
- Assuming idempotent `Resolve` makes duplicate propagation harmless. It protects
  the value, not `fn`'s side effects.
- Storing the `sync.Once` by value in something that gets copied — copying a
  `Chain` copies the `Once`, and the propagation runs again.
