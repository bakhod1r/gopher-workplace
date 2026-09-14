# The Per-Batch Budget Lets A Run Blow Through Its GC Headroom

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The ingest pipeline sizes each batch from the allocation budget so that a whole run fits inside one GC cycle's headroom. It does not: the collector runs several times per run, pause time doubles under load, and the effect is worst on the machines with the largest live heap. The budget handed to a batch is derived from the heap *target* instead of the room above the live set, so the bigger the live heap the more the run overspends.

## Task

Fix the single planted bug in [gcbudgetscalebug.go](gcbudgetscalebug.go):

1. Find and fix the one bug so `Budget(L, G, n) * n` never exceeds `Headroom(L, G)`.
2. A single batch must still be allowed the whole headroom.
3. `Headroom`, `Batches`, and the zero-batch and zero-live guards keep their current behaviour.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Budget(1000, 100, 10)
Output: 100
```

**Example 2:**

```
Input:  Budget(1000, 50, 5)
Output: 100
```

**Example 3:**

```
Input:  Budget(1000, 100, 0)
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The GC target** | With GOGC=G the next cycle starts at `live*(1+G/100)`; only the `live*G/100` above it is spendable. |
| 2 | **Base selection** | A ratio has to be applied to the right base — the target already includes the live set. |
| 3 | **Budget invariants** | Assert `per-unit * units <= total`; that single inequality catches every wrong base. |

## Hint

`Headroom` already exists. Compare what it returns with what the budget is divided from.

## Validate

```bash
make verify
```
