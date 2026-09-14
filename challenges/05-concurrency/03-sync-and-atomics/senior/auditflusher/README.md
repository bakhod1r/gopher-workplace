# Audit Flusher

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Audit records are buffered and shipped in batches by a ticker. On a quiet service the ticker fires thousands of times between records, so "flush an empty buffer" is by far the most common call — and it must be as safe as the batching path.

The code in [auditflusher.go](auditflusher.go) compiles, ships batches correctly, and wedges the whole service on the first idle tick. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Flush` so that:

1. A non-empty buffer is shipped, counted, and emptied.
2. An empty buffer ships nothing, counts no batch, and returns 0.
3. Every path out of `Flush` releases the mutex.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
f.Record("login"); f.Flush()   => 1
```

**Example 2:**

```
NewFlusher().Flush()           => 0
```

**Example 3:**

```
f.Flush(); f.Record("login"); f.Buffered()   => 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The quiet path is the hot path** | On an idle service the empty branch runs far more often than the batching one. |
| 2 | **`defer mu.Unlock()`** | One statement that covers every current and future exit. |
| 3 | **Delayed blame** | The leak is silent; the next `Record` is what hangs. |
| 4 | **Bounded waits in tests** | Every call is wrapped in a deadline, so a leaked lock is reported, not hung. |

## Hint

Two `return` statements, one `Unlock`.

## Validate

```bash
make verify
go test -race ./...
```
