# Two Context Errors, One Bucket

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The proxy classifies every backend failure so the retry budget and the error budget can be driven off the class. Only `ErrBackendTimeout` counts against the backend's reliability target. That counter has read zero for a month while latency alerts keep firing — the timeouts are being filed as clients walking away.

The code in [apiproxy.go](apiproxy.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Proxy` so that:

1. A successful call returns the body and a nil error.
2. `context.DeadlineExceeded`, wrapped or not, is classified `ErrBackendTimeout`.
3. `context.Canceled`, wrapped or not, is classified `ErrClientGone`.
4. Every other error is `ErrBackendFailed`, and each class wraps the original error.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Proxy(ctx, backend that answers)
Output: "pong", nil
```

**Example 2:**

```
Input:  Proxy(expired ctx, backend returning ctx.Err())
Output: "", ErrBackendTimeout wrapping context.DeadlineExceeded
```

**Example 3:**

```
Input:  Proxy(ctx, backend returning fmt.Errorf("write request: %w", context.Canceled))
Output: "", ErrClientGone wrapping context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sentinel classification** | One branch per class, so `errors.Is` gives exactly one answer. |
| 2 | **`%w` twice** | `fmt.Errorf("%w: %w", class, cause)` keeps both the class and the original reachable. |
| 3 | **Error budgets** | A class that absorbs two different failures makes the metric derived from it meaningless. |

## Hint

Ask which class a timeout ends up in, and who reads that number on Monday.

## Validate

```bash
make verify
go test -race ./...
```
