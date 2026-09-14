# A Pool That Allocates

**Level:** staff  
**Topic:** 12-design-patterns-in-go — object pool

## Context

The pool was added to take allocations off the request path, and by every
functional measure it works: buffers come back clean, capacity is preserved,
`Created` stays at 1 no matter how many requests run.

The allocation profile disagrees. `mallocgc` attributes one object per request to
the pool's own `Get`, and the GC pressure the pool was supposed to remove is
exactly where it was before. The pool recycles bookkeeping. It hands out
something new every time.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[poolescapebug.go](poolescapebug.go). Find it and fix it.

Required behaviour of `Get`:

- against a warm pool it returns **the pooled object itself** — `p.Put(b); p.Get() == b`;
- a warm borrow-and-return cycle **allocates nothing** (the graded test measures it);
- `Uses` rises across borrows, because every borrow lands on the same object;
- growth a borrower causes reaches the pooled object;
- an empty pool still allocates one buffer and counts it in `Created`.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
b := p.Get(); p.Put(b); again := p.Get()
Output: again == b, again.Uses == 2
```

**Example 2:**

```
testing.AllocsPerRun(2000, func(){ b := p.Get(); p.Put(b) })
Output: 0
```

**Example 3:**

```
1000 × p.With(...); p.Created()
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Object pool pattern** | The pool's product is *memory reuse*. An implementation that returns correct-but-fresh objects has kept the API and dropped the purpose. |
| 2 | **Identity vs equality** | `*parked` is an equal Buffer; `parked` is the same Buffer. Only one of them keeps the pool's array in play for the caller. |
| 3 | **Escape analysis** | `&handed` on a local forces a heap allocation, per call, in the hottest function in the package. |
| 4 | **Slice header copies** | Copying a struct copies the header, not the array — so capacity *appears* preserved while the object around it is new every time. |
| 5 | **Cheap-looking copies** | A struct copy reads as free. In a per-request path it is an allocation plus GC work, multiplied by request rate. |
| 6 | **`testing.AllocsPerRun`** | Makes "the pool actually pools" an assertion instead of a claim. Correctness tests cannot see this bug at all. |
| 7 | **Observable reuse** | A `Uses` counter (or identity comparison) turns "is it really the same object?" into something a test can ask. |

## Hint

Everything in `Get` is right except one `*`.

## Validate

```bash
make verify
```
