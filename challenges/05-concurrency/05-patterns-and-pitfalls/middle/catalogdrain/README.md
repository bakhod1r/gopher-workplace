# Catalog Reindex Graceful Drain

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The catalog reindexer runs as a pool of workers over the SKU list. When a deploy starts, the orchestrator closes a shutdown channel and expects the pool to stop *gracefully*: no new SKU is picked up, but a SKU already in a worker's hands is finished so the index is never left half-written. The report tells the next run which SKUs still need doing.

## Task

Implement the stubbed function in [catalogdrain.go](catalogdrain.go) so that:

1. Feed SKUs to `workers` goroutines over a jobs channel (a count below 1 means 1).
2. Once `shutdown` is closed the feeder hands out nothing more; the remaining SKUs go to `Skipped` unchanged.
3. A worker that already took a SKU always finishes it — the result goes to `Reindexed`.
4. Sort both slices before returning, and return empty (non-nil) slices where there is nothing to report.
5. Every input SKU appears exactly once across the two slices.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  DrainCatalog(open shutdown, ["a" "b"], 2, reindex)
Output: {Reindexed:["idx:a" "idx:b"] Skipped:[]}
```

**Example 2:**

```
Input:  DrainCatalog(closed shutdown, ["a" "b" "c"], 3, reindex)
Output: {Reindexed:[] Skipped:["a" "b" "c"]}
```

**Example 3:**

```
Input:  DrainCatalog(open shutdown, nil, 2, reindex)
Output: {Reindexed:[] Skipped:[]}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Graceful drain | Shutdown stops the *producer*, not the consumers; closing the jobs channel is what ends the workers. |
| 2 | Non-blocking pre-check | A `select` with `default` reads the shutdown flag without racing a ready worker, making an already-closed signal deterministic. |
| 3 | Two writers, two owners | The feeder alone writes `Skipped`; the workers write `Reindexed` under one mutex. |
| 4 | Waiting for both groups | The report may only be read after the feeder *and* every worker has finished. |

## Hint

Feeder loop: first `select { case <-shutdown: skip; continue; default: }`, then `select { case jobs <- sku: case <-shutdown: skip }`. Workers deliberately do **not** check `shutdown`.

## Validate

```bash
make verify
```
