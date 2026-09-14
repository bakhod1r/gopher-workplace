# Reusable Byte Buffers

## Intuition

A pool is a free list with manners. `Get` asks "is there one lying around?" and
falls back to making one; `Put` says "I am done, someone else can have it".
`sync.Pool` implements exactly that, with a per-P fast path so the common case
does not touch a lock, and it is allowed to throw its contents away whenever the
collector runs — which is why `New` is mandatory and why nothing may *depend* on
a buffer coming back.

The object being reused is the backing array, not the slice header. Resetting
means `b[:0]`: same array, length zero.

## Approach

1. `NewBufferPool` stores `size` and sets `pool.New` to a closure returning
   `make([]byte, 0, size)`.
2. `Get` type-asserts the `any` from the pool back to `[]byte` and re-slices it
   to length 0.
3. `Put` checks `cap(b) >= size` and pools `b[:0]`.
4. `Join` gets a buffer, appends every part and separator, converts to a string,
   puts the (possibly regrown) buffer back, and returns.

## Solution

```go
func NewBufferPool(size int) *BufferPool {
	if size < 1 {
		size = 1
	}
	p := &BufferPool{size: size}
	p.pool.New = func() any { return make([]byte, 0, size) }
	return p
}

func (p *BufferPool) Get() []byte {
	b := p.pool.Get().([]byte)
	return b[:0]
}

func (p *BufferPool) Put(b []byte) {
	if cap(b) < p.size {
		return
	}
	p.pool.Put(b[:0]) //nolint:staticcheck // slice-in-pool is the shape this puzzle teaches
}

func (p *BufferPool) Join(parts []string, sep string) string {
	b := p.Get()
	for i, part := range parts {
		if i > 0 {
			b = append(b, sep...)
		}
		b = append(b, part...)
	}
	s := string(b)
	p.Put(b)
	return s
}
```

## Walkthrough

`Join([]string{"a","b","c"}, "-")` takes a 64-byte buffer, appends `a`, `-`,
`b`, `-`, `c`, and calls `string(b)` — which **copies** those five bytes into an
immutable string. That copy is what makes it safe to hand the array straight
back to the pool on the next line; returning `b` instead would give the caller a
window onto memory the next `Get` is about to overwrite.

`TestJoinGrowsBeyondThePoolSize` builds ~1200 bytes from a 4-byte pool. `append`
outgrows the pooled array and allocates a bigger one, so the `b` that reaches
`Put` is a *different* array from the one `Get` returned — and because `Put`
only checks `cap(b) >= size`, that bigger array is the one that gets pooled.
Next call starts with the roomier buffer. Pooling the pre-append `b` would throw
that growth away every time.

`TestPutDropsUndersizedBuffers` puts fifty 4-byte buffers into a 128-byte pool.
All fifty are rejected, so every subsequent `Get` misses and calls `New`.

## Pitfalls

- `p.pool.Put(b)` without `b[:0]`: `Get` then returns a non-empty buffer and the
  next `append` writes *after* the stale data.
- Resetting in `Get` **and** in `Put` is harmless; resetting in neither means
  every reuse leaks the previous payload.
- `make([]byte, size)` instead of `make([]byte, 0, size)` in `New` — length,
  not capacity, so the first `append` starts at offset `size`.
- Returning the buffer itself from `Join` instead of `string(b)`: the caller now
  holds pooled memory that the next `Get` will scribble on.
- Calling `Put` before `string(b)` — same aliasing hazard, one line earlier.
- Assuming a `Put` guarantees the next `Get` reuses it. `sync.Pool` drops its
  contents on GC; tests that assert reuse of a specific buffer are flaky by
  construction.
- Putting back the slice you had *before* `append`, discarding any growth, so a
  large payload reallocates on every single call.
