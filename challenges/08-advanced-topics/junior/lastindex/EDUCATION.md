# Search From The Back

## Intuition

Reading backward, the first match you meet is the last match in the slice, so there is nothing to remember and nothing to overwrite.

## Approach

1. Loop `i` from `len(b)-1` down to 0.
2. Return `i` on the first `b[i] == c`.
3. Return -1 after the loop.

## Solution

```go
// LastIndex returns the index of the final occurrence of c in b, or -1.
//
// The scan runs from the end so the first match found is already the answer.
//
// Examples:
//
// 	LastIndex([]byte("abcb"), 'b') => 3
func LastIndex(b []byte, c byte) int {
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == c {
			return i
		}
	}
	return -1
}
```

## Walkthrough

For `"aaa"` the loop starts at index 2, matches immediately, and returns 2 — the other two matches are never examined.

## Pitfalls

- Starting at `len(b)` and panicking on the first read.
- Using `i > 0` and missing a match at index 0.
- Returning 0 instead of -1 for "not found", which collides with a real hit at index 0.
