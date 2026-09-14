# Trim Both Ends Without Allocating

## Intuition

A slice already describes a window into an array. Trimming is therefore not a data operation at all — it is moving the window's start forward and its end backward. Nothing about the bytes changes, so nothing has to be copied and nothing has to be allocated.

The cost of that cheapness is aliasing: the caller still owns the array, and the two slices are now two names for overlapping memory.

## Approach

1. Return early for a nil `b`.
2. If `b` starts with `prefix` (and `prefix` is non-empty), advance the start by `len(prefix)`.
3. If what remains ends with `suffix` (and `suffix` is non-empty), pull the end back by `len(suffix)`.
4. Return the resliced window.

## Solution

```go
import "bytes"

// Trim removes prefix from the front of b and suffix from the back,
// each at most once and only when present.
//
// The result is a reslice of b, so it shares b's backing array and
// allocates nothing. A nil b reports nil.
//
// Examples:
//
// 	Trim([]byte("<<hi>>"), []byte("<<"), []byte(">>")) => []byte("hi")
func Trim(b, prefix, suffix []byte) []byte {
	if b == nil {
		return nil
	}
	if len(prefix) > 0 && bytes.HasPrefix(b, prefix) {
		b = b[len(prefix):]
	}
	if len(suffix) > 0 && bytes.HasSuffix(b, suffix) {
		b = b[:len(b)-len(suffix)]
	}
	return b
}
```

## Walkthrough

For `b == "<<hi>>"` the prefix matches, so `b` becomes `b[2:]` — the same array, starting at index 2. `unsafe.SliceData` on the result is `&b[2]` of the original, which is how the test proves no copy happened. The suffix then matches on `"hi>>"`, so the length drops by two and the window is exactly `"hi"`.

For `b == "ab"` with both markers `"ab"`, the prefix step leaves a zero-length window. `bytes.HasSuffix` of an empty slice against `"ab"` is false, so the second step does nothing and the result stays empty rather than going negative.

## Pitfalls

- Testing the suffix against the original `b` instead of the already-trimmed window, which can trim past the start on short inputs.
- Skipping the empty-marker guard: `bytes.HasSuffix(x, nil)` is true, and `b[:len(b)-0]` is harmless here but the same pattern hides real off-by-ones.
- Treating the result as private. Writing through it edits the caller's buffer, and a caller who keeps the trimmed slice keeps the whole original array alive.
