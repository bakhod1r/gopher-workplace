# Cron Fan-Out

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

On every tick the scheduler fires each due job, sometimes several times — a partitioned roll-up runs once per shard, for instance. Jobs are independent and so are the runs within a job, so the tick fans out twice. The tick report lists one row per job, in schedule order, with how many runs succeeded and how many failed; a paused job (zero runs) still gets a row.

## Task

Implement the exported function(s) in [cronfanout.go](cronfanout.go) so that:

1. Pre-size `results` with `make([]Result, len(jobs))`; goroutine `i` owns `results[i]` entirely.
2. Set `results[i].Name` first, so a job with no runs still appears in the report.
3. For a job with `Runs > 0`, spawn one goroutine per run writing into its own `outcomes[attempt]` slot.
4. Join the runs with an inner `sync.WaitGroup`, then tally OK/Failed from `outcomes`.
5. Return an empty non-nil slice for no jobs, and never call `run` for a non-positive `Runs`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  FireJobs([]Job{{"half", 4}}, run)   // odd attempts fail
Output: [{half 2 2}]
```

**Example 2:**

```
Input:  FireJobs([]Job{{"paused", 0}, {"rollup", 1}}, run)
Output: [{paused 0 0} {rollup 1 0}]
```

**Example 3:**

```
Input:  FireJobs(nil, run)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Struct slots as owned state** | `results[i]` is a whole struct owned by one goroutine — several fields, still no lock. |
| 2 | **Nested goroutine trees** | The runs of a job form a subtree joined before that job reports done. |
| 3 | **Tally after join** | Counting from `outcomes` after `inner.Wait()` avoids atomics entirely. |
| 4 | **Degenerate inputs** | Zero and negative run counts are configuration, not errors — report them, do not fire them. |

## Hint

Because a single goroutine owns `results[i]`, plain `results[i].OK++` is safe here — the increments happen after the inner join, on one stack.

## Validate

```bash
make verify
```
