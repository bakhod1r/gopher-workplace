# Clickstream Enrichment Resequencer

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

Every clickstream event is enriched with a geo lookup before it reaches the warehouse loader. The lookups are slow and independent, so they run on a pool. The loader, however, is strictly ordered: it appends to a partitioned file and expects events in stream order. So the pool's out-of-order completions have to be put back in order before delivery — a re-sequencing buffer, exactly like the one a TCP receiver keeps.

## Task

Implement the stubbed function in [eventenrich.go](eventenrich.go) so that:

1. Enrich the events on a pool of `workers` goroutines (a count below 1 means 1).
2. Call `deliver` exactly once per event, from a **single** goroutine, in stream order — holding early completions until their turn.
3. Return the delivered records in stream order.
4. On the first enrichment error, cancel the pool and return that error with a nil slice.
5. Return `ctx.Err()` with a nil slice for an already-finished context, and `nil, nil` for an empty stream.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  EnrichStream(live ctx, ["a" "b"], 4, enrich, deliver)
Output: ["out:a+geo" "out:b+geo"], nil
```

**Example 2:**

```
Input:  EnrichStream(live ctx, ["a" "bad-b" "c"], 4, enrich, deliver)
Output: nil, errEnrich
```

**Example 3:**

```
Input:  EnrichStream(cancelled ctx, ["a"], 4, enrich, deliver)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Re-sequencing buffer | Hold out-of-order arrivals in a `map[int]T` keyed by sequence, and emit while the next sequence is present. |
| 2 | Sequence tagging | Every job carries its stream position; without it the pool's output cannot be reordered. |
| 3 | Single-goroutine sink | Confining `deliver` to the collector goroutine makes ordering *and* safety a property of the design. |
| 4 | Concurrent collect | The collector must run while the pool works; collecting afterwards would need an unbounded buffer. |

## Hint

Collector: `next := 0`; on each result store `pending[seq] = value`, then `for { v, ok := pending[next]; if !ok { break }; deliver(v); delete(pending, next); next++ }`.

## Validate

```bash
make verify
```
