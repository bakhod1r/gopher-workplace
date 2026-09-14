# The Workers That Never Hear The Bell

## Intuition

`for j := range p.in` blocks until the channel yields a value or is closed. A boolean field is invisible to it — the workers keep waiting, `wg.Wait()` never returns, and the goroutines live as long as the process.

## Approach

1. Close the job channel to signal shutdown before waiting.

## Solution

```go
close(p.in)
```

## Walkthrough

`Stop` sets `stopped = true` and calls `p.wg.Wait()`. Every worker is parked in a channel receive that no flag can wake, so `Wait` blocks forever and the caller hangs — in a server, one leaked pool per request. Closing `p.in` makes each `range` loop drain what is left and then exit, `wg.Done` fires, `Wait` returns, and the results are collected. The order matters: close first, then wait.

## Pitfalls

- Closing from inside a worker: the other workers are still receiving, and any in-flight `Submit` panics with "send on closed channel".
- Calling `Stop` twice — the second `close` panics; guard with the `stopped` flag if the API allows it.
- Reaching for a `context` or a `done` channel instead; both work, but they need a `select` in the worker loop, and the close is the smaller fix here.
