# A Cancel Func Fired in the Wrong Scope

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The tracing agent flushes finished spans in batches, all under one export context so a collector outage stops the whole flush at once. Since a refactor pulled the context construction into a helper, every flush fails immediately and the span buffer overflows.

The code in [tracespan.go](tracespan.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `newExportContext` so that:

1. `newExportContext` returns a context that is still live when the helper returns.
2. The cancel func is handed to the caller, who releases it after the flush.
3. Batches are sent under one shared context carrying the flush budget.
4. The export stops at the first failure and reports how many batches were accepted.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ExportSpans(ctx, time.Minute, 3 batches, ok collector)
Output: 3, nil
```

**Example 2:**

```
Input:  ExportSpans(ctx, time.Minute, nil, ok collector)
Output: 0, ErrNoBatches
```

**Example 3:**

```
Input:  ExportSpans(ctx, time.Minute, 3 batches, collector failing on batch-1)
Output: 1, errCollectorDown
```

_Explanation:_ the flush stops at the first refusal.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancel func ownership** | Whoever owns the context's lifetime owns the cancel — a constructor returns it, it does not call it. |
| 2 | **`defer` scope** | `defer` fires when its *own* function returns, not when the caller is done with the value. |
| 3 | **Constructor-style context helpers** | Returning `(ctx, cancel)` is the idiom precisely so the caller controls the end. |

## Hint

The helper returns two things and disposes of one of them on the way out.

## Validate

```bash
make verify
go test -race ./...
```
