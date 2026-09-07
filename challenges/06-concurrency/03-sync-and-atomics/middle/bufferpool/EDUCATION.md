# Pooled Access-Log Encoder

## Intuition

A `sync.Pool` is not a cache and not a resource pool — it is a hint to the allocator: "I will need another one of these very soon, keep it warm." `Get` returns either something a previous goroutine handed back or, failing that, whatever `New` builds. It may also return nothing you put in, because the GC empties pools. That is why a pool is only ever safe for *temporaries* whose contents you overwrite anyway.

The buffer discipline follows from that. You borrow, you reset, you fill, you copy out what you need, you hand back. The copy is the important step: once the buffer is in the pool, another goroutine owns it, and anything still pointing into it is a bug the race detector will happily prove for you.

## Approach

1. `NewEncoder`: clamp size, build `e`, then set `e.pool.New` to a closure over `e` that counts an allocation and returns `&buf` where `buf := make([]byte, 0, size)`.
2. `Encode`: `bufp := e.pool.Get().(*[]byte)` and immediately `buf := (*bufp)[:0]` — the reset.
3. Append route, `' '`, `appendStatus`, `'\n'`.
4. `line := string(buf)` — this copies the bytes onto the heap as an immutable string.
5. `*bufp = buf[:0]` to keep any capacity `append` grew, `e.pool.Put(bufp)`, `e.lines.Add(1)`, return `line`.

## Solution

```go
func NewEncoder(size int) *Encoder {
	if size <= 0 {
		size = 64
	}
	e := &Encoder{size: size}
	e.pool.New = func() any {
		e.allocs.Add(1)
		buf := make([]byte, 0, size)
		return &buf
	}
	return e
}

func (e *Encoder) Encode(route string, status int) string {
	bufp := e.pool.Get().(*[]byte)
	buf := (*bufp)[:0]

	buf = append(buf, route...)
	buf = append(buf, ' ')
	buf = appendStatus(buf, status)
	buf = append(buf, '\n')
	line := string(buf)

	*bufp = buf[:0]
	e.pool.Put(bufp)
	e.lines.Add(1)
	return line
}
```

## Walkthrough

Five hundred sequential `Encode("/orders", 200)` calls:

- The first `Get` finds the pool empty, so `New` runs: one allocation, `allocs == 1`.
- The line is built, copied into a string, and the pointer goes back into the pool.
- The second `Get` finds that same pointer on this P's private slot and returns it. `New` does not run. Repeat 498 more times.
- `Allocs()` lands at a handful — one per P the goroutine happened to run on, plus any the GC cleared — against 500 lines. That is the ratio the test asserts.

The concurrent test runs sixty-four goroutines encoding distinct routes. Each borrows its *own* buffer, so the lines never interleave; a naive implementation with one shared `e.buf` field both races and produces `"/svc/7 200\n/svc/12 201\n"`-style garbage.

`TestEncoderPreviousLinesSurvive` builds one short line, then twenty long ones through the same recycled buffer. Because step 4 copied, the first line is still `"/checkout 200\n"` at the end.

## Pitfalls

- **Pooling the slice, not a pointer to it.** `pool.Put(buf)` where `buf` is `[]byte` boxes the three-word header into an interface on every call — an allocation per request, which is what you were trying to avoid. `go vet`'s `SA6002` analogue in staticcheck flags this.
- **Forgetting `*bufp = buf`.** `append` may have moved the backing array; without writing the new header back you return the *old, smaller* buffer to the pool and reallocate on every long line.
- **Not resetting after `Get`.** The buffer arrives holding the previous request's bytes, so lines come out concatenated.
- **Returning something that aliases the buffer** — e.g. `unsafe` string tricks, or handing the `[]byte` itself to the caller — after `Put`. The next `Get` overwrites it under the caller's feet.
- **Using a single shared buffer field guarded by nothing.** Passes a single-goroutine test, fails `-race` instantly.
- **Treating the pool as a cache with guaranteed hits.** The GC drops pool contents at every cycle; `New` must always be able to produce a working buffer, and no correctness may depend on getting a recycled one.
