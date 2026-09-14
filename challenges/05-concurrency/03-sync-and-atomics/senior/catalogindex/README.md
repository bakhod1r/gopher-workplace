# Catalog Index

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The product catalogue and its inverted index sit behind separate mutexes so the background reindex job does not block the import pipeline for its whole run. Both subsystems are touched by both operations: a write updates the catalogue and then the index; a reindex reads the catalogue and replaces the index.

The code in [catalogindex.go](catalogindex.go) compiles, passes every sequential test, and freezes the service the first time an import overlaps a reindex. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Reindex` so that:

1. Both mutexes are held while the index is rebuilt from the catalogue.
2. Concurrent `Put` and `Reindex` calls never deadlock.
3. The rebuilt index contains every catalogue entry.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Put("sku-1", "tools"); s.Skus("tools")   => [sku-1]
```

**Example 2:**

```
s.Put("sku-2", "tools"); s.Put("sku-1", "tools"); s.Reindex(); s.Skus("tools")   => [sku-1 sku-2]
```

**Example 3:**

```
imports and reindexes running concurrently   => both complete
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock ordering** | Two locks, two orders, one cycle — the only reliable cure is a single global order. |
| 2 | **Order is a module invariant** | It has to hold across every function in the package, not just within one. |
| 3 | **Hold-and-wait** | Each goroutine holds one mutex and waits for the other; neither will yield. |
| 4 | **Bounded waits in tests** | The deadlock is reported with a deadline instead of hanging the suite. |

## Hint

Write down the order `Put` takes the two mutexes, then the order `Reindex` takes them.

## Validate

```bash
make verify
go test -race ./...
```
