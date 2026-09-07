# Trade Ledger Merge

## Intuition

An ordered merge cannot use `select`: `select` picks whichever arm is *ready*, and readiness has nothing to do with sequence order. The merge needs one value of lookahead from each feed and a plain comparison.

## Approach

1. Create `out` and one goroutine with `defer close(out)`.
2. Prime both heads with comma-ok receives.
3. While either head is live, emit the smaller one (ties go east) and refill that side only.
4. When a feed closes, its `ok` goes false and the condition steers everything to the other side.

## Solution

```go
func MergeTradeFeeds(east, west <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		e, eok := <-east
		w, wok := <-west

		for eok || wok {
			switch {
			case eok && (!wok || e <= w):
				out <- e
				e, eok = <-east
			default:
				out <- w
				w, wok = <-west
			}
		}
	}()

	return out
}
```

## Walkthrough

east `1,4,9`, west `2,3`. Heads are 1 and 2 — 1 wins, east refills to 4. Now 2 < 4, west emits and refills to 3, then 3 < 4 and west refills; that receive returns `0, false`. From then on `wok` is false, so the first case is chosen whenever `eok` holds, and 4 then 9 drain out. Both `ok` flags are false, the loop ends, and the deferred close releases the consumer's `range`.

## Pitfalls

- Using `select` over the two feeds: correct as a fan-in, wrong for an ordered merge.
- Comparing against a stale head after a feed closed — `e` keeps its last value, so `!wok` must short-circuit the comparison.
- `<` instead of `<=` still works here, but dropping duplicates (skipping equal values) silently loses trades.
- Closing `out` from the caller rather than the producing goroutine.
