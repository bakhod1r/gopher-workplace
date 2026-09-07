# Payment Settlement Batch

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The settlement job pushes a batch of authorised payments to the acquirer. An acquirer decline is not a "skip this one" event — the batch is reconciled as a unit, so a decline has to surface as an error and stop the remaining work.

The code in [settleerror.go](settleerror.go) compiles and has all the machinery for that: a shared `firstErr`, a mutex, a cancellable context. It still returns success for a batch that failed. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SettleBatch` so that:

1. The first settlement error is recorded and returned with a nil slice.
2. Recording the error also cancels the run, so the pool stops settling the rest of the batch.
3. A clean batch still returns its receipts in batch order.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
SettleBatch(live ctx, ["a" "b"], 2, settle) => ["stl:a" "stl:b"], nil
```

**Example 2:**

```
SettleBatch(live ctx, ["a" "bad-b" "c"], 3, settle) => nil, errSettle
```

**Example 3:**

```
SettleBatch(live ctx, nil, 2, settle) => nil, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Error propagation across goroutines** | An error produced in a worker only exists if the worker writes it somewhere the caller reads. |
| 2 | **`continue` as a swallow** | Skipping a failed item leaves a zero value in its slot and no trace that anything went wrong. |
| 3 | **First-error + cancel** | Recording under a mutex and cancelling once turns local failure into a batch-wide stop. |
| 4 | **Silent partial success** | The most expensive kind of bug: money moves for some rows and nobody is told about the rest. |

## Hint

`firstErr`, `mu` and `cancel` are all declared, and the epilogue already reads them. Who was supposed to write to them?

## Validate

```bash
make verify
go test -race ./...
```
