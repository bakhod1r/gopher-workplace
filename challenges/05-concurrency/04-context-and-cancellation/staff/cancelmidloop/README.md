# Cancel Mid-loop

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A reindex walks millions of documents and runs for minutes. The operator watching it needs cancellation to mean *stop now* — because they are cancelling for a reason: the cluster is overloaded, the mapping was wrong, the deploy is being rolled back.

The code in [cancelmidloop.go](cancelmidloop.go) compiles, respects an already-cancelled context and processes every document otherwise. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Reindex` so that:

1. An uncancelled run processes every document and returns `nil`.
2. A context cancelled before the call processes nothing and returns `context.Canceled`.
3. A cancel 100 documents into a million-document run stops within a handful of documents.
4. A deadline that passes mid-run stops the run and returns `context.DeadlineExceeded`.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Reindex(ctx, 1000 docs, apply)     => 1000, nil
```

**Example 2:**

```
cancel() before the call            => 0, context.Canceled
```

**Example 3:**

```
cancel() after 100 of 1_000_000     => ~100, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation is polled** | Nothing interrupts a running loop; the loop has to look. |
| 2 | **Where to check** | Once per iteration, before the unit of work — cheap, and bounded in how much it overshoots. |
| 3 | **`ctx.Err()` vs `<-ctx.Done()`** | In a CPU-bound loop, the non-blocking `Err()` is the right probe. |
| 4 | **Report how far you got** | The count returned alongside the error is what makes a resumable job resumable. |

## Hint

Count how many times the context is consulted during a run over a million documents.

## Validate

```bash
make verify
go test -race ./...
```
