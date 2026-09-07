# Upload Validation Scan

## Intuition

Starting a goroutine is a promise to end it. The scanner already has an escape hatch — `case <-cancel` — but an escape hatch nobody opens is just decoration, and the goroutine parks on its next send for the lifetime of the process.

## Approach

1. Note that `cancel` is created and watched, but never closed.
2. After the caller receives its answer, no further value will be read from `rejected`.
3. Close `cancel` there, before returning.

## Solution

```go
	row, ok := <-rejected

	// CHANGE CODE BELOW THIS LINE
	close(cancel)
	// CHANGE CODE ABOVE THIS LINE

	return row, ok
```

## Walkthrough

An upload with several bad rows: the scanner sends the first one, the caller receives it and returns. The scanner finds the next bad row and parks on `rejected <- row` — the channel is unbuffered and nobody will ever receive again — so that goroutine, its stack, and everything the closure captured stay alive. Closing `cancel` makes the escape arm ready, the scanner returns, and its deferred `close(rejected)` runs. When every row is valid, the loop simply ends and the close makes the caller's receive yield `("", false)`; closing `cancel` afterwards is harmless.

## Pitfalls

- `defer close(cancel)` placed before the goroutine starts is equivalent here — but only because the function returns immediately after the receive.
- Buffering `rejected` so the scanner never blocks: the goroutine finishes, and the scan still runs to the end of a huge upload for an answer nobody wants.
- Closing `cancel` inside the scanner, which makes the goroutine responsible for cancelling itself.
- Relying on garbage collection: a goroutine blocked on a channel is a root, and is never collected.
