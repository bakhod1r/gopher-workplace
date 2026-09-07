# Payment Batch Settlement

## Intuition

Fan-out/fan-in has a conservation law: every value sent must be received. When the collector loop runs one iteration short, one settlement reference is left in the channel and one slot of the output slice keeps its zero value — an empty string that looks like a processor failure but is really an arithmetic mistake.

## Approach

1. Count the sends: exactly `len(payments)`, one per goroutine.
2. Count the receives: the loop runs from `1` to `len(payments)-1`, so `len(payments)-1` times.
3. Start the counted loop at `0`.

## Solution

```go
	refs := make([]string, len(payments))
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i < len(payments); i++ {
		// CHANGE CODE ABOVE THIS LINE
		r := <-results
		refs[r.index] = r.ref
	}
```

## Walkthrough

With two payments, two goroutines each deposit a tagged result into the buffered channel and exit. The buggy loop receives once, fills one slot, and returns — the other reference is still sitting in the channel and the file ships with a blank line. Because the channel is buffered, nothing blocks and nothing warns you. Starting at `0` receives both values and every index is filled in, whichever goroutine finished first.

## Pitfalls

- "Fixing" it by changing the bound to `<= len(payments)`: now the loop receives one value too many and blocks forever on the last one.
- Using `range results` instead: nobody closes that channel, so the loop never ends.
- Reading the results slice before the loop completes — the tail is still zero-valued.
- Making the channel unbuffered "to catch the leak": the extra goroutine then blocks forever instead of exiting, trading a wrong answer for a leak.
