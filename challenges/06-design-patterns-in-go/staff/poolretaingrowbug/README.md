# The Pool Is the Leak

**Level:** staff  
**Topic:** 06-design-patterns-in-go — object pool

## Context

Ordinary requests use a few kilobytes of scratch space. Once in a while — a
report export, an unusually large upload — one request grows its buffer into the
megabytes.

RSS climbs to the high-water mark of those rare requests and never comes back
down. There is no leak in the usual sense: nothing is unreachable, every buffer is
accounted for, and `Idle` looks reasonable. The pool is simply keeping every
buffer it is ever handed, including the ones that grew to 4 MiB, forever.

`MaxRetain` says what the pool is willing to keep. Nothing consults it.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[poolretaingrowbug.go](poolretaingrowbug.go). Find it and fix it.

Required behaviour of `Put`:

- buffers with capacity **at or under** `MaxRetain` are reset and parked, as now;
- a buffer that grew past `MaxRetain` is **dropped**, not parked, and counted in
  `Discards`;
- `nil` is ignored and is not a discard;
- ordinary reuse keeps working: a warm borrow must still allocate nothing;
- across a workload with a long tail of large requests, `RetainedBytes` stays
  bounded (the graded test runs 200 requests, one in twenty of them 4 MiB).

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
b.Data = make([]byte, 0, 1024); p.Put(b)
Output: Idle() == 1 — ordinary buffers are kept
```

**Example 2:**

```
b.Data = make([]byte, 0, 8<<20); p.Put(b)
Output: Idle() == 0, Discards() == 1
```

**Example 3:**

```
200 requests, every 20th of them 4 MiB; p.RetainedBytes()
Output: a few kilobytes — not megabytes
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A pool is a retention policy** | Everything parked is memory that will not be released. Deciding what *not* to keep is half the design. |
| 2 | **High-water-mark memory** | Keep-everything converges on one worst-case buffer per concurrent request, so RSS tracks the peak and never falls. |
| 3 | **Reachable is not leaked — and is just as expensive** | No tool reports this as a leak; the heap profile shows live, intentional, useless bytes. |
| 4 | **`cap` is the cost, `len` is the use** | A buffer reset to `len 0` still owns its whole array. Capacity is what the pool is retaining. |
| 5 | **Tail-driven sizing** | Sizing a pool from p50 requests and feeding it p99 buffers is how a modest service ends up holding gigabytes. |
| 6 | **Discard is cheap** | Dropping the outlier costs one rare allocation; keeping it costs memory for the process's lifetime. |
| 7 | **Bounding the right quantity** | The ceiling belongs on total retained bytes, not on any single buffer — that is the number that hurts. |

## Hint

`Put` resets the buffer and parks it. It never asks how big the thing it is
parking is.

## Validate

```bash
make verify
```
