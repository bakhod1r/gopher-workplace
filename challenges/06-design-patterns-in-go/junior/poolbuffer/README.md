# Reusable Byte Buffers

**Level:** junior  
**Topic:** 06-design-patterns-in-go — object pool

## Context

A log shipper formats a few hundred thousand lines a second. Each line is built
in a scratch `[]byte` that lives for a microsecond and is then thrown away, so
the garbage collector spends most of its time on buffers nobody wanted to keep.

The fix is an object pool: hand the scratch buffer back when you are done with
it and take it out again next time instead of asking the allocator.

## Task

Implement the stub(s) in [poolbuffer.go](poolbuffer.go):

1. `NewBufferPool(size)` — build a pool whose fresh buffers have at least `size`
   bytes of capacity (a size below 1 counts as 1).
2. `Get` — return a buffer with length 0 and capacity at least the pool's size,
   reusing a returned buffer when one is available.
3. `Put` — hand a buffer back, dropping any buffer smaller than the pool's size
   so `Get` never returns something too small.
4. `Join` — concatenate `parts` with `sep`, building the result in a pooled
   buffer and returning that buffer before it returns the string.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  p := NewBufferPool(64); b := p.Get()
Output: len(b) == 0, cap(b) >= 64
```

**Example 2:**

```
Input:  b := p.Get(); b = append(b, "dirty"...); p.Put(b); c := p.Get()
Output: len(c) == 0      // reused, but empty
```

**Example 3:**

```
Input:  p.Join([]string{"a", "b", "c"}, "-")
Output: "a-b-c"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Object pool** | Reuse costs a `Put` and a `Get`; the point is to stop the allocator from seeing short-lived objects at all. |
| 2 | **`sync.Pool`** | A per-processor free list with a `New` function for misses. It may drop anything at any time, so it is a cache, never a guarantee. |
| 3 | **Length vs capacity** | Reuse means keeping the capacity and resetting the length: `b[:0]` recycles the array, `make` throws it away. |
| 4 | **Append semantics** | `append` reuses the backing array while it fits and reallocates when it does not, which is why the returned buffer must be re-`Put`, not the one you started with. |
| 5 | **Pool invariants** | A pool is only useful if everything inside it satisfies the same contract — hence rejecting undersized buffers on the way in. |
| 6 | **Escaping the pool** | `string(b)` copies, so the returned string stays valid after the buffer goes back; returning `b` itself would hand out pooled memory. |

## Hint

`Get` and `Put` do not have to hand the *same* slice header back and forth —
what is being reused is the array underneath it, and `b[:0]` is how you keep it.

## Validate

```bash
make verify
```
