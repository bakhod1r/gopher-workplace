# Metric Window Roll-Up

## Intuition

`defer close(writer)` is a promise that the channel will be closed exactly once, on the way out, whatever happens in between. An explicit `close(writer)` at the bottom of the body does not replace that promise — it runs first, and then the deferred one runs on an already-closed channel and panics.

## Approach

1. Spot the two closes: the `defer` on line one and the explicit call at the end.
2. The `defer` is the better one: it covers every exit path.
3. Delete the explicit close.

## Solution

```go
	if count > 0 {
		writer <- sum
	}

	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

Samples `1,2,3,4` with window 2. The sums 3 and 7 are written correctly. Then the explicit `close(writer)` runs, the function returns, and the deferred `close(writer)` fires on the closed channel: "close of closed channel". The remote-write loop has already seen both values, so from the consumer's side everything looked fine right up to the crash. Removing the explicit close leaves exactly one, and the empty-series case closes cleanly too.

## Pitfalls

- Deleting the `defer` instead: it works here, and it stops covering early returns if any are added later.
- Wrapping the close in `sync.Once` — correct output, but it advertises that ownership is unclear when it is not.
- Recovering from the panic in the caller: the series is already truncated by then.
- Closing from the remote-write loop after it drains; the producer owns the writer, so it owns the close.
