# Order Panic

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The nightly pricing run splits the order book into one contiguous range per worker. The third-party pricing library panics on payloads it does not recognise, so each worker recovers — and the run does not crash any more. What it does instead is come back with 70% of the book unpriced, because a single poisoned order silently ends its worker's entire range.

The code in [orderpanic.go](orderpanic.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `PriceOrders` so that:

1. A panic costs exactly one order — the rest of that worker's range is still priced.
2. A 100,000-order batch with 10 poisoned payloads comes back fully priced apart from those 10 — the graded constraint.
3. The poisoned count is exact, and the run never takes the process down.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
PriceOrders([]string{"a", "bb"}, 1, price)     => [1 2], 0
```

**Example 2:**

```
PriceOrders([]string{"boom", "bb"}, 1, price)  => [0 2], 1
```

**Example 3:**

```
PriceOrders(nil, 4, price)                     => [], 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`recover` unwinds to where the `defer` lives** | It does not resume at the panicking statement; execution continues after the function whose deferred call recovered. |
| 2 | **Scope of the recovery decides the blast radius** | Registered per goroutine, one panic ends the goroutine's whole loop. Registered per item, it ends one iteration. |
| 3 | **A recovered panic can still be a data-loss incident** | The process survives, the log is quiet, and the output is silently incomplete — the worst of the three outcomes to detect. |
| 4 | **An inner function per iteration** | Wrapping the risky call in an immediately-invoked closure gives the `defer` a scope of exactly one item, at the cost of one function call. |

## Hint

After `recover` runs, which statement executes next — the next order, or the one after the loop?

## Validate

```bash
make verify
go test -race ./...
```
