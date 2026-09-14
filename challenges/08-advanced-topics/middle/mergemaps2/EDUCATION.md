# Combine Two Maps, Right Wins

## Intuition

"Right wins" is not a comparison — it is an order. Write the loser first and let the winner overwrite it.

## Approach

1. `make(map[string]int, len(a)+len(b))`.
2. Copy `a` in, then copy `b` in.
3. Return the new map.

## Solution

```go
// Merge returns a new map holding the entries of a overlaid with those
// of b.
//
// Neither input is modified. The result is preallocated for the worst case
// so it does not rehash while filling.
//
// Examples:
//
// 	Merge({"x": 1}, {"x": 2, "y": 3}) => {"x": 2, "y": 3}
func Merge(a, b map[string]int) map[string]int {
	out := make(map[string]int, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
```

## Walkthrough

Ranging a nil map yields nothing, so both nil cases fall through the same two loops and still return the empty map the `make` produced.

## Pitfalls

- Returning `a` with `b` merged into it, which mutates the caller's map.
- Copying `b` first and then `a`, which gives the wrong winner.
- Returning nil when both inputs are nil, which panics the caller's first write.
