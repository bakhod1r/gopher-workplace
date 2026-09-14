# Emit Lines Without A Buffer Per Line

## Intuition

Whoever calls this in a loop knows how long the buffer should live; the function does not. Handing the buffer in and out puts that decision in the right place.

## Approach

1. Range `rows`.
2. `dst = append(dst, r...)` then `dst = append(dst, '\n')`.
3. Return `dst`.

## Solution

```go
// Lines appends each row followed by a newline to dst and returns it.
//
// The caller owns dst and reuses it across calls, so Lines allocates only
// when dst genuinely lacks the capacity.
//
// Examples:
//
// 	Lines(buf[:0], []string{"a"}) => []byte("a\n")
func Lines(dst []byte, rows []string) []byte {
	for _, r := range rows {
		dst = append(dst, r...)
		dst = append(dst, '\n')
	}
	return dst
}
```

## Walkthrough

Nothing here truncates `dst` — resetting is the caller's job with `buf[:0]`, which is what makes the capacity survive between calls.

## Pitfalls

- Starting from `var out []byte` and ignoring `dst`, which drops the caller's prefix and allocates every call.
- Truncating `dst` inside the function, which makes it impossible to append to an existing buffer.
- Forgetting to assign the result of `append` back to `dst`.
