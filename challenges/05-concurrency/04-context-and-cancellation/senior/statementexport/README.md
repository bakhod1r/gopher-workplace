# Retrying Long After Nobody Is Waiting

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Monthly statements are rendered by a service that is busy at month end, so the export retries with a backoff between attempts. Customers give up and reload; the render farm keeps grinding through retries for requests whose sockets closed minutes ago.

The code in [statementexport.go](statementexport.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `GenerateStatement` so that:

1. Cancellation is checked between attempts, before the backoff wait.
2. A request that ends between attempts stops the retry loop and returns `ctx.Err()`.
3. The first successful render returns its document immediately.
4. Exhausted attempts return the last attempt's error; zero attempts render nothing.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  GenerateStatement(ctx, 3, ticks, renderer that works)
Output: "statement-2026-08.pdf", nil
```

_Explanation:_ one attempt.

**Example 2:**

```
Input:  GenerateStatement(ctx, 2, ticks, renderer always busy)
Output: "", errRendererBusy
```

_Explanation:_ two attempts, then give up.

**Example 3:**

```
Input:  GenerateStatement(ctx, 3, ticks, customer gives up during attempt 1)
Output: "", context.Canceled
```

_Explanation:_ no second attempt is made.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Checking between attempts** | The gap between two attempts is a decision point: is this retry still wanted? |
| 2 | **Where the time goes** | The backoff is the longest part of a retry loop, so it is where cancellation must be observed. |
| 3 | **Retry budgets** | Attempts bound the work; the context bounds the *caller's* patience — both are needed. |

## Hint

The renderer checks the context on every attempt. What happens in between?

## Validate

```bash
make verify
go test -race ./...
```
