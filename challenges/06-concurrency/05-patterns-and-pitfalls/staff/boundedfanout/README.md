# Bounded Fan-out

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

`Process` runs a downstream call over every item of a batch. That downstream service has a hard concurrency ceiling: `limit` is what this service is allowed to have in flight, and exceeding it does not make this service slower — it gets this service throttled, for every request it serves.

The batch size comes from the customer, so it is bounded by nothing this code controls.

The code in [boundedfanout.go](boundedfanout.go) compiles, returns results in item order and is race-free. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Process` so that:

1. Results stay in item order, one per item.
2. At most `limit` calls are in flight at any instant.
3. With `limit == 1` the calls do not overlap at all.
4. A 50_000-item batch does not hold one goroutine per item.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Process(items, 8, do)   => at most 8 concurrent calls
```

**Example 2:**

```
Process(items, 1, do)   => strictly serialised
```

**Example 3:**

```
Process(nil, 4, do)     => empty result
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fan-out needs a bound** | The parallelism must come from *your* limit, never from the input's length. |
| 2 | **Acquire before `go`** | Taking the slot in the loop is what stops the goroutines being created at all. |
| 3 | **Goroutines are cheap, not free** | 50_000 of them is stacks, scheduler pressure and 50_000 downstream calls. |
| 4 | **Index writes keep order** | Slot-per-item writes give ordering without any coordination. |

## Hint

Count the goroutines this loop creates for a 50_000-item batch, and count the ones the downstream service will see.

## Validate

```bash
make verify
go test -race ./...
```
