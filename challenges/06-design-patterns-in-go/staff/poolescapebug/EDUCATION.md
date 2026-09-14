# A Pool That Allocates

## The bug

`Get` takes the parked buffer, **dereferences it into a local**, and returns the
address of that local:

```go
parked := p.free[n-1]
…
handed := *parked      // a copy of the struct
handed.Uses++
return &handed         // …whose address escapes to the heap
```

Every borrow therefore allocates a fresh `Buffer` on the heap. The parked object
is dropped on the floor, and the caller works with a new one that merely happens
to hold the same slice header.

## Why it looks correct

Almost every consequence you would test for is still right. The slice header was
copied, so `cap(b.Data)` is preserved and the array *is* reused — the expensive
part looks fine. `Reset` works. `Uses` still climbs, because the copy is what gets
returned to the pool and copied again next time. `Created` stays at 1, because the
free list is never empty. Every functional test passes.

The copy also reads as free. `handed := *parked` is a struct copy of two words;
nobody thinks of that as an allocation. But `&handed` makes it escape, so it is
one — in the function that runs once per request.

The only two things that can tell the difference are pointer identity and an
allocation count, and neither is something a correctness test usually asks for.

## The fix

Hand back the object itself:

```go
if n := len(p.free); n > 0 {
	parked := p.free[n-1]
	p.free[n-1] = nil
	p.free = p.free[:n-1]

	parked.Uses++
	return parked
}
```

`parked` already points at heap memory the pool owns, so returning it allocates
nothing, and the caller's appends grow the array the pool will get back.

Nil-ing `p.free[n-1]` before shrinking still matters for a different reason: the
truncated region of the slice keeps its backing array, and a live pointer left
there would keep a handed-out buffer reachable long after the pool has lent it.

## Walkthrough

`TestWarmBorrowDoesNotAllocate` is the dial. `AllocsPerRun` reports 1 per Get/Put
cycle under the bug — one heap `Buffer` per borrow — and 0 with the fix. That
single object per request is exactly the cost the pool was introduced to remove,
so the buggy pool is pure overhead: locking, bookkeeping and an allocation.

`TestPutThenGetReturnsTheSameObject` states the property in the other language:
`again != b` under the bug. It is worth having both, because identity explains
*why* the allocation happens while the allocation count explains why it matters.

`TestGrowthReachesThePool` shows the half that still works and is therefore
misleading. The copied header points at the same array, so growth does survive —
which is why profiles show allocation without any obvious loss of capacity, and
why the bug can sit in a hot path for a long time.

## Pitfalls

- `return &Buffer{Data: parked.Data, Uses: parked.Uses + 1}` — the same bug
  written out longhand.
- Returning `Buffer` by value and having callers take its address: the escape just
  moves to the call site, once per request.
- Keeping the copy "so the caller cannot corrupt the pooled object": the caller is
  *supposed* to write into the pooled object; `Put` resets it.
- Nil-ing the freed slot after shrinking the slice (`p.free = p.free[:n-1]` first),
  which writes past the new length.
- Trusting `Created` as the reuse metric. It counts the pool's own allocations,
  not the ones `Get` makes on the way out.
- Benchmarking ns/op instead of allocations: the copy is fast, and the GC cost it
  creates shows up somewhere else entirely.
