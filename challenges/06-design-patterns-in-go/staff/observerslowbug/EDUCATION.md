# One Slow Observer Blocks Them All

## Intuition

The snapshot already removed the reason to serialise: once the observer list is
copied, nothing the delivery loop touches is shared. Calling them one after another
is then a choice — and it makes publish latency the *sum* of every sink's latency.
Add a webhook that occasionally takes 200 ms and every publish in the process takes
200 ms longer.

Fanning out turns that sum into a maximum. The publisher still waits for everyone,
so the contract is unchanged; only the shape of the waiting is.

## Approach

1. Start one goroutine per snapshot entry.
2. `wg.Add(1)` before launching, `defer wg.Done()` inside.
3. `wg.Wait()` before returning, so `Notify` keeps its "all observers have been
   called" guarantee.

## Solution

```go
var wg sync.WaitGroup
for _, o := range snapshot {
	wg.Add(1)
	go func() {
		defer wg.Done()
		o.OnEvent(event)
	}()
}
wg.Wait()
```

Go 1.22 and later give each iteration its own `o`, so no `o := o` shadow is needed.

## Walkthrough

Eight observers sleeping 50 ms: serially that is 400 ms, and the test measured 407 ms.
Concurrently every sleep overlaps, so `Notify` returns in a little over 50 ms — the
ceiling of 200 ms separates the two without depending on scheduler luck.

`TestNotifyWaitsForEveryObserver` pins the other half of the contract: dropping
`wg.Wait()` would make `Notify` fast and wrong, returning before the sinks have seen
the event.

## Pitfalls

- Launching goroutines without waiting: publish becomes fire-and-forget, and a test
  that inspects observer state right after `Notify` sees nothing.
- `wg.Add(1)` inside the goroutine — `Wait` can return before the goroutine has
  even registered.
- Delivering under `s.mu`: concurrent or not, that lets one slow observer block
  `Attach` and every other `Notify`.
- Ranging `s.observers` directly in the goroutines instead of the snapshot,
  reintroducing a data race with `Attach`.
- Bounding the fan-out with a worker pool sized 1 — technically concurrent, still serial.
- Assuming observers are safe to call concurrently with each other: they run on
  different goroutines now, which is a contract change worth documenting.
