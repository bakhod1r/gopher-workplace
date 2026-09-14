# Split At The Final Separator

## Intuition

Splitting a string is choosing two windows onto bytes that already exist. The only real work is finding where to put the boundary.

## Approach

1. `i := strings.LastIndexByte(s, sep)`.
2. Return `s, "", false` when `i < 0`.
3. Return `s[:i], s[i+1:], true`.

## Solution

```go
import "strings"

// CutLast splits s around the last occurrence of sep.
//
// Both results are substrings of s, so no bytes are copied. When sep is
// absent, before is s and after is empty.
//
// Examples:
//
// 	CutLast("a/b/c", '/') => "a/b", "c", true
func CutLast(s string, sep byte) (before, after string, found bool) {
	i := strings.LastIndexByte(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+1:], true
}
```

## Walkthrough

For `"abc/"` the index is 3, so `after` is `s[4:]` — an empty string at the very end of `s`, which is legal and distinct from "not found".

## Pitfalls

- Using `s[i:]` for the tail, which leaves the separator attached.
- Reaching for `strings.Split` and indexing the last element, which allocates a slice per call.
- Treating an empty `after` as "not found", which loses the trailing-separator case.
