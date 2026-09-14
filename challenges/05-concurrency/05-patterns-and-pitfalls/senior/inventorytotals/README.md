# Warehouse Stock Roll-Up

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The nightly stock take walks every count line and folds it into one roll-up: how many lines were counted and how many units they represent. The walk runs on a pool because the valuation step is slow, and the empty shelves are collected separately for the replenishment team.

The code in [inventorytotals.go](inventorytotals.go) compiles, passes every small test, and reports totals that are quietly too low on a real stock take. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `TotalStock` so that:

1. `Lines` equals the number of count lines and `Units` their exact sum, whatever the worker count.
2. The empty-shelf list is unchanged: sorted, non-nil, one entry per zero line.
3. The program is free of data races under `go test -race`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
TotalStock([{a 2} {b 3}], 2, weigh) => {2 5}, []
```

**Example 2:**

```
TotalStock([{a 0}], 2, weigh) => {1 0}, ["a"]
```

**Example 3:**

```
TotalStock(nil, 2, weigh) => {0 0}, []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Read-modify-write** | `x++` and `x += n` are three machine steps; two goroutines interleaving them lose one update. |
| 2 | **A mutex already in scope** | The empty list is guarded; the accumulator is the same shared state and needs the same protection. |
| 3 | **Critical section size** | Lock around the arithmetic only — never around `weigh`, or the pool becomes single-threaded. |
| 4 | **Silent under-counting** | No panic, no error: just a total that is a little bit wrong, differently on every run. |

## Hint

One piece of shared state in that loop is protected. Count the others.

## Validate

```bash
make verify
go test -race ./...
```
