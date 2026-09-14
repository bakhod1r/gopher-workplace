# A Six-Byte Header Is Holding A Megabyte

## Intuition

The garbage collector frees arrays, not slice windows. A six-byte view into a one-megabyte array is a live reference to that array, so the megabyte survives as long as the view does. Severing the reference requires a new allocation.

## Approach

1. Clamp `n` into `[0, len(buf)]` as before.
2. Allocate a destination of exactly `n` bytes.
3. `copy` the prefix into it and return the destination.

## Solution

```go
// Head returns the first n bytes of buf as a value that is independent of
// buf: it must not share the backing array and must not keep the rest of
// the allocation reachable.
//
// Examples:
//
//	Head([]byte("hello world"), 5) => []byte("hello"), cap 5
//	Head([]byte("hi"), 10)         => []byte("hi"), cap 2
//	Head(nil, 3)                   => empty, cap 0
func Head(buf []byte, n int) []byte {
	if n < 0 {
		n = 0
	}
	if n > len(buf) {
		n = len(buf)
	}
	out := make([]byte, n)
	copy(out, buf)
	return out
}
```

## Walkthrough

`buf[:n]` returns the right bytes, so every content assertion passes and the function reads as finished. What it also carries is `cap(buf)` and the original data pointer. `TestHeadDoesNotRetainTheBigArray` pins both: it compares `cap` against `n` and compares `unsafe.SliceData` of the result against `unsafe.SliceData` of the input. `TestHeadIsNotAliasedByLaterWrites` pins the other half of the same defect — a later write through `buf` shows up in a value the caller believes it owns.

## Pitfalls

- Trimming capacity with `buf[:n:n]` — the data pointer still targets the large array, so the retention is unchanged.
- Returning the copy but sizing it from `len(buf)` instead of `n`, which reintroduces spare capacity holding nothing useful.
- Assuming a small `cap` proves independence; identity of the backing array is the property under test.
