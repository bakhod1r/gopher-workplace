# API Token Bucket Gate

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

The public API fronts each tenant with a token bucket implemented as a buffered channel: a refill goroutine tops it up, and each admitted request removes one token. When the bucket is empty the gateway must answer `429` immediately — a request that queues behind the refiller would blow the latency budget.

## Task

Implement the stubbed function in [tokengate.go](tokengate.go) so that:

1. Each request takes one token if one is available right now.
2. A request that finds the bucket empty is throttled — the function must never block.
3. Both result slices preserve the input order, and are `nil` when empty.
4. Tokens are consumed, not returned: the bucket the caller passed in is left with the leftover budget.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  tokens 2, requests r1,r2,r3
Output: admitted [r1 r2], throttled [r3]
```

**Example 2:**

```
Input:  tokens 0, requests r1
Output: admitted nil, throttled [r1]
```

**Example 3:**

```
Input:  tokens 5, requests r1
Output: admitted [r1], throttled nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Buffered channel as a counter | Capacity is the burst size and `len(ch)` is the tokens on hand — no mutex needed. |
| 2 | Non-blocking receive | `select { case <-ch: ... default: ... }` turns "wait for a token" into "is there a token?". |
| 3 | `chan struct{}` | A zero-width element type: the *fact* of the value is the signal, and it costs no memory. |
| 4 | Bidirectional parameter | The gate only receives, but the caller keeps the same `chan struct{}` for its refiller to send on. |

## Hint

One loop, one `select` with two arms: `case <-tokens` admits, `default` throttles. That `default` is the whole difference between a rate limiter and a queue.

## Validate

```bash
make verify
```
