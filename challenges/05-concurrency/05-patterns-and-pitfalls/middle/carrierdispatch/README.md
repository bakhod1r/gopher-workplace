# Per-Carrier SMS Dispatch

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The SMS gateway keeps one connection per carrier and delivers strictly in the order it receives messages on that connection. A long message split into two parts must arrive in order or the handset shows gibberish. So the dispatcher partitions the outbox by carrier: each carrier gets one goroutine that sends its messages one at a time, and different carriers run in parallel.

## Task

Implement the stubbed function in [carrierdispatch.go](carrierdispatch.go) so that:

1. Partition the outbox by carrier, preserving each carrier's message order.
2. Run one goroutine per carrier; within a carrier, send strictly one message at a time.
3. Return a map from carrier to its receipts in outbox order.
4. On the first send error, cancel the other carriers and return that error with a nil map.
5. Return `ctx.Err()` with a nil map for an already-finished context, and `nil, nil` for an empty outbox.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  DispatchByCarrier(live ctx, [{att a} {tmo b} {att c}], send)
Output: {"att":["att/a" "att/c"] "tmo":["tmo/b"]}, nil
```

**Example 2:**

```
Input:  DispatchByCarrier(live ctx, [{att a} {tmo bad-x}], send)
Output: nil, errSend
```

**Example 3:**

```
Input:  DispatchByCarrier(cancelled ctx, [{att a}], send)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Partition by key | Grouping first turns "ordered per key, parallel across keys" into ordinary sequential loops inside goroutines. |
| 2 | Goroutine-owned slice | Each carrier goroutine owns its receipts slice, so ordering and safety come free. |
| 3 | Pre-built map | Create every carrier's entry before launching, then only read the map concurrently. |
| 4 | Serial inside, parallel outside | Concurrency is a property of a level of the design; the inner loop stays strictly sequential on purpose. |

## Hint

Group into `map[string][]Message` first. Then one goroutine per key, writing into a `map[string][]string` slot that already exists — reading a map concurrently is safe, growing it is not.

## Validate

```bash
make verify
```
