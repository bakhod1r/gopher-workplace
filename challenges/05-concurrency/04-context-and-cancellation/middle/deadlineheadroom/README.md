# Keep Headroom When Forwarding a Deadline

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

In a gRPC chain the inbound deadline travels with the request: A gives B 500ms, B calls C, C calls D. If every hop forwards its full remaining budget, the deepest service returns an answer at exactly the moment its caller gives up — and the work is thrown away at every level on the way back. Each hop therefore reserves a little headroom for itself: enough to serialise the response and write it to the wire. And if the remaining time is already smaller than that headroom, the honest move is to fail immediately rather than start a call that cannot finish in time.

## Task

Implement the exported function(s) in [deadlineheadroom.go](deadlineheadroom.go) so that:

1. Return `("", ctx.Err())` if the inbound context is already finished.
2. Read the inbound deadline with `ctx.Deadline()`. When there is none, forward `ctx` unchanged to `call`.
3. Otherwise compute the time left minus `headroom`; if that is zero or negative, return `("", ErrInsufficientDeadline)` without calling downstream.
4. Derive the outbound context with `context.WithDeadline(ctx, inbound.Add(-headroom))` and `defer cancel()`.
5. Return whatever `call` returns, unchanged.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  CallWithHeadroom(ctx with a 1h deadline, time.Minute, call)
Output: "inventory: 12", nil   (downstream deadline = inbound − 1 minute)
```

**Example 2:**

```
Input:  CallWithHeadroom(ctx with no deadline, time.Minute, call)
Output: "inventory: 12", nil   (downstream context has no deadline either)
```

**Example 3:**

```
Input:  CallWithHeadroom(ctx with 1h left, 2h headroom, call)
Output: "", ErrInsufficientDeadline   (downstream never called)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`ctx.Deadline()`** | Returns the time and an `ok` flag; a context with no deadline is normal, not an error. |
| 2 | **`WithDeadline` vs `WithTimeout`** | Here the absolute inbound time minus headroom is the natural expression — `WithTimeout(ctx, d)` is just `WithDeadline(ctx, now.Add(d))`. |
| 3 | **Fail fast on an impossible budget** | Starting an RPC that is guaranteed to time out costs a connection, a downstream goroutine, and a wasted query. |

## Hint

`deadline, ok := ctx.Deadline()` — handle `!ok` first, then do the arithmetic on the absolute time, not on a duration you recompute later.

## Validate

```bash
make verify
```
