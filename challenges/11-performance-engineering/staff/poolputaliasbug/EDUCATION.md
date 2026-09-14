# The Buffer That Went Back Too Early

## Intuition

`out := buf` does not copy anything. It makes a second slice header describing
exactly the same backing array. One line later that array is handed back to the
pool, so the caller is holding a live view of memory the pool now considers
free. The next `Get` writes over it.

## Approach

1. Recognise that the record has to stop depending on the pooled array before
   `Put` runs.
2. Copy the bytes into a fresh array owned by the caller.
3. Leave `Put(buf)` where it is — returning the buffer promptly is the point of
   the pool.

## Solution

```go
out := append([]byte(nil), buf...)
```

## Walkthrough

With a pool of one buffer: `Render(p, 111, []int{9})` fills the buffer with
`111:9`, aliases it as `out`, and puts it back. `Render(p, 222, []int{8})` gets
that same buffer, resets it to length 0 and writes `222:8` into the same array.
The first caller's slice header still says "5 bytes starting at that address",
so reading it now yields `222:8`. Under concurrency the two writers overlap and
the result is torn rather than merely stale, which is why the 2000-goroutine
test reports corrupted records and `-race` reports a write/read conflict.
`append([]byte(nil), buf...)` allocates a 5-byte array for the caller; the
pooled array is then free to be reused with no observable effect.

## Pitfalls

- Moving `p.Put(buf)` after the `return` — unreachable, and it does not run.
  Deferring it has the same aliasing problem, just later.
- `out := buf[:len(buf):len(buf)]` — a full slice expression only caps future
  appends; it still points at the pooled array.
- Returning `string(buf)` and converting back — that does copy, but it changes
  the function's signature and costs two conversions instead of one copy.
