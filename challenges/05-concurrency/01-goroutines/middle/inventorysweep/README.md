# Inventory Sweep

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

The nightly stock sweep visits every distribution centre and, inside each one, every storage bin. Bin scans are slow and independent, so the sweep fans out twice. The report is keyed by site name — and two rows in the config can name the same site, in which case their counts belong together.

## Task

Implement the exported function(s) in [inventorysweep.go](inventorysweep.go) so that:

1. Spawn one goroutine per warehouse, and inside it one goroutine per bin.
2. Give each warehouse its own counter slot — `make([]atomic.Int64, len(warehouses))` — and add bin counts into it.
3. Join the bin goroutines with an inner `sync.WaitGroup` before the warehouse goroutine returns.
4. Build the result map **after** `Wait`, summing slots that share a name.
5. Return an empty non-nil map when there are no warehouses; a warehouse with no bins reports 0.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  SweepWarehouses([]Warehouse{{"ams", []string{"A1"}}, {"ber", []string{"B12", "B3"}}}, count)
Output: map[ams:2 ber:5]
```

**Example 2:**

```
Input:  SweepWarehouses([]Warehouse{{"ams", []string{"A1"}}, {"ams", []string{"A234"}}}, count)
Output: map[ams:6]
```

**Example 3:**

```
Input:  SweepWarehouses(nil, count)
Output: map[]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Never write a map concurrently** | Even distinct keys race; collect into indexed slots and assemble the map single-threaded. |
| 2 | **Nested goroutine trees** | The inner `WaitGroup` is declared inside the outer goroutine, one per warehouse. |
| 3 | **`atomic.Int64` per slot** | Many bin goroutines add into one warehouse slot, so the slot itself must be atomic. |
| 4 | **Key collisions** | The `+=` in the assembly loop is what makes duplicate site names sum rather than overwrite. |

## Hint

`make([]atomic.Int64, n)` gives you `n` independently usable zero-valued counters — take the address implicitly with `totals[i].Add(...)`, and never copy an `atomic.Int64` by value.

## Validate

```bash
make verify
```
