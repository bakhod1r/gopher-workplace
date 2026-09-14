# Keep Only The Newest n

## Intuition

A ring never moves data. The values stay where they were written and the cursor moves instead, so the cost per write is constant no matter how many writes came before.

## Approach

1. Write `v` to `r.buf[r.next]`.
2. Set `r.next = (r.next + 1) % len(r.buf)`.
3. Increment `r.n` only while `r.n < len(r.buf)`.

## Solution

```go
// Ring is a fixed-size circular buffer of the most recent values.
type Ring struct {
	buf  []int
	next int
	n    int // values written so far, capped at len(buf)
}

// NewRing returns a ring holding at most size values. A size below 1 is
// treated as 1.
func NewRing(size int) *Ring {
	if size < 1 {
		size = 1
	}
	return &Ring{buf: make([]int, size)}
}

// Items returns the stored values, oldest first, in a new slice.
func (r *Ring) Items() []int {
	out := make([]int, 0, r.n)
	start := 0
	if r.n == len(r.buf) {
		start = r.next
	}
	for i := 0; i < r.n; i++ {
		out = append(out, r.buf[(start+i)%len(r.buf)])
	}
	return out
}

// Write stores v, overwriting the oldest value once the ring is full.
//
// The buffer is allocated once by NewRing and never grows: writing is a
// store plus an index bump.
//
// Examples:
//
// 	r := NewRing(2); Write(1); Write(2); Write(3); Items() => [2 3]
func (r *Ring) Write(v int) {
	r.buf[r.next] = v
	r.next = (r.next + 1) % len(r.buf)
	if r.n < len(r.buf) {
		r.n++
	}
}
```

## Walkthrough

`Items` uses `r.next` as the oldest position only when `r.n == len(r.buf)` — which is why `n` must stop growing at the buffer length rather than counting every write.

## Pitfalls

- Incrementing `n` unconditionally, so `Items` reads past the buffer.
- Advancing the cursor before storing, which leaves one slot unwritten and drops a value.
- Using `append` and reslicing, which reallocates and abandons the fixed-capacity guarantee.
