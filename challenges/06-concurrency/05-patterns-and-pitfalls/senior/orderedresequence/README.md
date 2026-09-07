# Clickstream Resequencer

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Every clickstream event is enriched with a geo lookup before it reaches the warehouse loader. The lookups are slow and independent, so they run on a pool. The loader is strictly ordered: it appends to a partitioned file and expects events in stream order.

The code in [orderedresequence.go](orderedresequence.go) compiles, enriches every event exactly once, and hands the loader a scrambled stream. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `EnrichStream` so that:

1. `deliver` is called exactly once per event, in stream order, from the collector goroutine.
2. The returned records are in stream order.
3. Every result is consumed, so no worker is left blocked on its send.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
EnrichStream(["a" "b"], 4, enrich, deliver) => ["out:a+geo" "out:b+geo"]
```

**Example 2:**

```
EnrichStream(["a"], 4, enrich, deliver) => ["out:a+geo"]
```

**Example 3:**

```
EnrichStream(nil, 4, enrich, deliver) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A pool destroys order** | Completion order is scheduler order; if order matters, it has to be rebuilt. |
| 2 | **Re-sequencing buffer** | Hold arrivals in `map[int]T` keyed by sequence and emit while the next sequence is present. |
| 3 | **The sequence tag is the fix** | `result.seq` is already carried through the pool — it exists precisely for this. |
| 4 | **Bounded buffer** | The map only ever holds what is genuinely in flight, so it stays about worker-count sized. |

## Hint

The result carries a field the collector never reads.

## Validate

```bash
make verify
go test -race ./...
```
