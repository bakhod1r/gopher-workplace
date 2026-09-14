# Join In One Allocation

## Intuition

Concatenation has no unknowns: every input length is already in hand. One pass to add them up buys the right array, and the second pass just fills it.

## Approach

1. Return nil when `parts` is empty.
2. Sum `len(p)` over all parts and add `len(parts)-1`.
3. `make([]byte, 0, n)`, then append each part with a separator before all but the first.

## Solution

```go
// Join concatenates parts with sep between them.
//
// The exact output length is known before any byte is written, so the result
// is allocated once and never grown.
//
// Examples:
//
// 	Join([][]byte{[]byte("a"), []byte("b")}, ',') => []byte("a,b")
func Join(parts [][]byte, sep byte) []byte {
	if len(parts) == 0 {
		return nil
	}
	n := len(parts) - 1
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for i, p := range parts {
		if i > 0 {
			out = append(out, sep)
		}
		out = append(out, p...)
	}
	return out
}
```

## Walkthrough

For two parts of 2 and 3 bytes with one separator, `n` is 6, and the final slice has len 6 and cap 6 — the exact-capacity test checks that the sizing was not padded.

## Pitfalls

- Starting from `n := 0` and appending a trailing separator to fix the count.
- Using `make([]byte, n)` and then appending, which doubles the length.
- Computing `len(parts)-1` before the empty guard, which underflows to a huge capacity.
