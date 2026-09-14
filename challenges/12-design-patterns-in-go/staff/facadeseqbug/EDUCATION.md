# Eight Backends, One At A Time

## Intuition

Everything about this code says "concurrent". There is a `sync.WaitGroup`, an
`Add(1)` per backend, a `defer wg.Done()`, per-index result slots so no two
workers touch the same memory, and a `wg.Wait()` before the results are read. It
is the textbook fan-out shape — with one keyword missing.

`func() { … }()` calls the closure. `go func() { … }()` starts it. Without the
`go`, every worker runs to completion before the next one is created, the
`WaitGroup` counter is decremented before it is ever incremented again, and
`wg.Wait()` returns instantly on a counter that is already zero. The concurrency
machinery is all present and does exactly nothing.

This is why the bug survives review: readers pattern-match on the `WaitGroup` and
see "fan-out". It survives testing too, because every functional assertion still
passes — serial execution is a *correct* way to compute the same answer. Only the
clock knows.

## Approach

1. Notice that the failure is purely a latency failure: all the result assertions pass.
2. Confirm the results are already race-safe — each worker owns `panels[i]` and
   `errs[i]`, distinct indices in slices whose backing arrays never grow.
3. Add the `go`.

## Solution

```go
var wg sync.WaitGroup
for i, f := range d.fetchers {
	wg.Add(1)
	go func() {
		defer wg.Done()
		panel, err := f.Fetch(ctx)
		if err != nil {
			errs[i] = fmt.Errorf("facadeseqbug: %s: %w", f.Name(), err)
			return
		}
		panels[i] = panel
	}()
}
wg.Wait()
```

`wg.Go(func() { … })`, added in Go 1.25, is the same thing with the `Add`/`Done`
bookkeeping folded in, and is equally acceptable:

```go
for i, f := range d.fetchers {
	wg.Go(func() { … })
}
```

## Walkthrough

With eight backends that each sleep 100 ms: the loop now creates eight goroutines
in microseconds, all eight sleeps overlap, and `wg.Wait()` blocks until the last
one returns — about 100 ms after the first started. Measured: 808 ms before, 101 ms
after, against a 300 ms ceiling.

Nothing downstream changes. The assembly loop after `wg.Wait()` walks `d.fetchers`
in declaration order, so the map and the joined error are built from the same
positions as before; a backend that finished first does not jump the queue in the
error message. That is the reason the results go into indexed slots rather than
into a shared map or an appended slice — position carries the ordering that
completion time destroys.

`ctx` is shared by all eight workers, which is fine: a `context.Context` is safe
for concurrent use, and the fan-out is exactly what its cancellation is for.

## Pitfalls

- Adding `go` but moving `wg.Wait()` inside the loop — that reserialises the calls
  while looking concurrent.
- Calling `wg.Add(1)` inside the goroutine instead of before it: `Wait` can then
  observe a zero counter and return before the workers have started.
- Writing results into a shared `map[string]string` from the workers — concurrent
  map writes, an immediate race and often a runtime throw.
- `append`ing errors from the workers into one slice: a race, and the order then
  depends on who finished first rather than on fetcher order.
- Reading `panels` or `errs` before `wg.Wait()` returns; the write is not
  guaranteed visible until the `Done`/`Wait` happens-before edge is established.
- Fanning out with an unbounded worker count when the backend list is caller-supplied
  and huge — real facades bound it, but bounding must not reintroduce a queue of one.
- Assuming the functional tests would have caught this. They cannot: serial and
  concurrent produce identical output, and only a wall-clock assertion separates them.
