# The Header That Came Back

**Level:** senior  
**Topic:** 06-design-patterns-in-go — object pool

## Context

The request pool was added to stop allocating a fresh scratch buffer per request,
and it worked: allocation dropped, latency dropped, nobody thought about it again.
Months later `Headers` was added to `Request` so the router could carry
`authorization` down the stack.

Now a support ticket says a customer saw a response computed under **another
tenant's** credentials — rarely, under load, never reproducibly. Nothing in the
router mixes tenants. The pool does.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[poolresetbug.go](poolresetbug.go). Find it and fix it.

Required behaviour of `Reset`:

- every field a caller can write is gone afterwards — `Body`, `TenantID`,
  `Headers`, `Trace`;
- the capacity of `Body` is kept, because that is what the pool is for;
- a reused `Request` still works: `AddHeader` on it behaves like a fresh one;
- it is idempotent.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
r.AddHeader("authorization", "Bearer secret"); r.Reset()
len(r.Headers)
Output: 0
```

**Example 2:**

```
p.Handle(acmeRequest); p.Handle(func(r *Request){ leaked = r.Headers["authorization"] })
Output: "" — nothing crosses between tenants
```

**Example 3:**

```
r.Body = append(r.Body, make([]byte, 1024)...); p.Put(r); back := p.Get()
cap(back.Body)
Output: unchanged — the grown array is reused
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Object pool pattern** | Reuse buys allocations and owes a reset. An incomplete reset is not a performance bug, it is a data-leak bug. |
| 2 | **Field-by-field resets rot** | A hand-written list is correct exactly until the next field is added — and nothing in the compiler notices. |
| 3 | **`*r = Request{...}`** | Zeroing the whole struct makes "every field" structural, so future fields reset themselves. |
| 4 | **Keeping capacity** | `r.Body[:0]` keeps the array; `nil` or a fresh `make` throws away the reason the pool exists. |
| 5 | **Maps are references** | A map field survives a `[:0]`-style reset untouched; `clear(m)` empties it in place, `m = nil` drops it entirely. |
| 6 | **Reset placement** | This pool resets on `Put`, so even a caller that panics cannot leak — as long as the reset is complete. |
| 7 | **Cross-tenant blast radius** | Pooled state is shared state. The bug's severity is set by the most sensitive field in the struct, not by how often it is hit. |

## Hint

Count the fields of `Request`. Then count the fields the reset touches.

## Validate

```bash
make verify
```
