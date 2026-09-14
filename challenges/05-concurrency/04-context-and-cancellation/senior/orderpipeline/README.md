# The Run Context That Ended at Stage One

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Order fulfilment runs as four stages under a single run context, so cancelling an order stops every stage still to come. Since a change meant to release resources sooner, every order fails at the second stage with `context.Canceled` — stock is reserved and nothing else ever happens.

The code in [orderpipeline.go](orderpipeline.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunPipeline` so that:

1. All stages run under one run context that stays live for the whole pipeline.
2. The run context is released exactly once, when the pipeline is over.
3. The first stage error stops the pipeline and is returned with the count completed.
4. An already-cancelled order runs at most one stage and reports `ctx.Err()`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  RunPipeline(ctx, 4 healthy stages)
Output: 4, nil
```

**Example 2:**

```
Input:  RunPipeline(ctx, stage 1 declining the card)
Output: 1, errCardDeclined
```

**Example 3:**

```
Input:  RunPipeline(cancelled ctx, 4 stages)
Output: 0, context.Canceled
```

_Explanation:_ the first stage sees the cancellation and stops.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancel scope** | A cancel func ends the context for *everything* derived from it, not just the last user of it. |
| 2 | **`defer cancel()`** | One deferred call already covers every exit path; a second call inside the loop is not cleanup. |
| 3 | **Shared run contexts** | One context per run is what lets a single cancel stop the remaining stages. |

## Hint

`cancel()` runs once per completed stage. What is still using `runCtx` when it does?

## Validate

```bash
make verify
go test -race ./...
```
