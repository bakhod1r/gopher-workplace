# The Chain Rebuilt a Million Times

**Level:** staff  
**Topic:** 12-design-patterns-in-go — chain of responsibility

## Context

The payment router links its handlers into a chain: each rail wrapped in a node
that knows who to try next. The handler set is decided at startup and never
changes afterwards — there is no API to add, remove or reorder a rail.

Then the rail count went from 16 to 64, and the profile changed shape. Throughput
fell, GC ran hot, and `link` objects dominated the allocation profile — millions of
them, all short-lived, all identical to the ones allocated for the previous
request. The handlers themselves are as cheap as they ever were.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[chainrebuildbug.go](chainrebuildbug.go). Find it and fix it.

Required behaviour of `Route`:

- the first handler that claims the request decides the response, and handlers
  behind it are never consulted;
- nil entries are skipped and an unclaimed request yields the zero `Response` and
  `false`;
- repeated routing through the same `Router` keeps giving the same answers;
- **per-request cost must not grow with the number of handlers.**

**Difficulty dial (allocation ceiling).** The graded test measures
`testing.AllocsPerRun` for `Route` at two chain lengths, 16 rails and 64, on a
request that walks the whole chain. Both must be **at most 1.0 allocation per
call**, and the 64-rail figure must not exceed the 16-rail one — measuring at two
sizes is what separates a constant cost from a linear one. The correct
implementation measures **0.00 at both sizes**; the buggy one measures **16.0 and
64.0** — exactly one `link` per handler, per request.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
AllocsPerRun(Route) on a 16-rail router / a 64-rail router

Want: 0.00 / 0.00      (constant: the chain is built once)
Got:  16.0 / 64.0      (linear: one link per handler, per request)
```

**Example 2:**

```
New(cash≤100, wire≤10000).Route({Amount: 5000})
Output: {wire 5000}, true      // already correct
```

**Example 3:**

```
New(nil, cash≤100, nil).Route({Amount: 900})
Output: {}, false      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | The linked chain is a *structure*; the request is *traffic*. Structure belongs to the constructor, traffic to the hot path. |
| 2 | **Immutability enables caching** | Because the handler set can never change, the derived chain can never go stale — which is exactly the precondition for building it once. |
| 3 | **Setup vs steady state** | An O(n) build is free once and ruinous per request; the same code is correct in one place and a bug in the other. |
| 4 | **Allocation profiling** | Millions of identical short-lived objects is the signature of derived state recomputed on a hot path. |
| 5 | **`testing.AllocsPerRun` at two sizes** | One measurement cannot tell a constant from a small linear term; two sizes make the slope visible. |
| 6 | **GC pressure** | Escaping garbage costs more than the allocation — it costs scan work and shortens every GC cycle for the whole process. |

## Hint

`New` already did this work. Look at what it stored and never read.

## Validate

```bash
make verify
```
