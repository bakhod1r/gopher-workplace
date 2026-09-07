# Pooled Access-Log Encoder

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every response writes one access-log line. Building it needs a scratch byte buffer, and at a few hundred thousand requests a second that buffer is pure garbage-collector pressure — allocated, filled, dropped, collected, forever.

`sync.Pool` fixes exactly this shape of problem: a per-P free list of temporary objects that later requests can borrow instead of allocating. The two things to get right are that the pooled item is a *pointer* (so putting it back does not allocate a fresh interface box), and that whatever you return to the caller does not still alias the buffer you just handed back to the pool.

## Task

Implement the exported function(s) in [bufferpool.go](bufferpool.go) so that:

1. `NewEncoder` clamps a non-positive size to 64 and installs a `pool.New` func that counts the allocation and returns a `*[]byte` with `make([]byte, 0, size)` behind it.
2. `Encode` gets a `*[]byte` from the pool and reslices it to zero length before writing.
3. `Encode` appends the route, a space, the status via the provided `appendStatus` helper, and a newline, then converts to a `string` — which copies, so the result never aliases the buffer.
4. `Encode` stores the (possibly regrown) buffer back through the pointer, puts it in the pool, and bumps the line counter.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  NewEncoder(64).Encode("/orders", 200)
Output: "/orders 200\n"
```

**Example 2:**

```
Input:  NewEncoder(0).Encode("/", 503)
Output: "/ 503\n"   // size clamped to 64
```

**Example 3:**

```
Input:  e := NewEncoder(64); for i := 0; i < 500; i++ { e.Encode("/orders", 200) }; e.Allocs()
Output: a small number, nowhere near 500
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.Pool** | A GC-aware free list for temporaries: `Get` may return a used item or call `New`; `Put` offers one back. |
| 2 | **Pool of pointers** | Pooling `[]byte` directly boxes the slice header on every `Put`; pool `*[]byte` instead. |
| 3 | **Reset before use** | `Get` hands back a *dirty* buffer — reslice to `[:0]`, never trust its contents. |
| 4 | **append may reallocate** | The grown slice must be written back through the pointer, or the growth is lost every time. |
| 5 | **No aliasing across the Put** | `string(buf)` copies; returning `unsafe`-style aliases of a recycled buffer corrupts earlier results. |

## Hint

`e.pool.New` is a closure, so it can capture `e` and call `e.allocs.Add(1)`. In `Encode`, keep the pointer *and* the slice: `bufp := e.pool.Get().(*[]byte); buf := (*bufp)[:0]`, and finish with `*bufp = buf[:0]`.

## Validate

```bash
make verify
go test -race ./...
```
