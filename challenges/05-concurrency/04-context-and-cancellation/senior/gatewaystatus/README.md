# Timeout Is Not the Same as Hang-Up

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The API gateway records a status for every upstream call. On-call rotates around two of them: 504 means the backend blew its deadline and someone must look, 499 means the client walked away and nobody should be woken. Since the last release the 504 panel has been flat at zero while latency alerts fire — the errors are landing in the wrong bucket.

The code in [gatewaystatus.go](gatewaystatus.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `GatewayStatus` so that:

1. A nil upstream error maps to `StatusOK`.
2. `context.DeadlineExceeded`, wrapped or not, maps to `StatusGatewayTimeout`.
3. `context.Canceled`, wrapped or not, maps to `StatusClientClosed`.
4. Every other error maps to `StatusInternalError`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  GatewayStatus(ctx, upstream that succeeds)
Output: 200
```

**Example 2:**

```
Input:  GatewayStatus(expired ctx, upstream returning ctx.Err())
Output: 504
```

_Explanation:_ the backend ran out of budget — our problem.

**Example 3:**

```
Input:  GatewayStatus(ctx, upstream returning fmt.Errorf("read body: %w", context.Canceled))
Output: 499
```

_Explanation:_ wrapping does not change what happened.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.Canceled` vs `DeadlineExceeded`** | Two different sentinels for two different incidents; only one of them is your fault. |
| 2 | **`errors.Is` through wrapping** | `%w` keeps the sentinel reachable; comparison with `==` would not survive the wrap. |
| 3 | **Error mapping order** | Overlapping branches collapse distinctions — test each sentinel separately. |

## Hint

Both context sentinels currently leave through the same door. Who gets paged when they do?

## Validate

```bash
make verify
go test -race ./...
```
