# Webhook Delivery Spill

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

Incoming events are turned into webhook deliveries inside the HTTP handler, which must answer the caller in single-digit milliseconds. Deliveries go on a bounded worker queue; when that queue is full the delivery is spilled to the dead-letter list, where the retry sweeper picks it up later.

Under burst traffic the handlers stop responding entirely.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [webhookspill.go](webhookspill.go) so that:

1. Deliveries that fit are queued and listed as accepted.
2. Deliveries that do not fit are spilled, in input order.
3. `EnqueueDeliveries` never waits for a worker.
4. Every delivery ends up in exactly one of the two lists.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  queue capacity 2, deliveries d1,d2,d3
Output: accepted [d1 d2], spilled [d3]
```

**Example 2:**

```
Input:  queue capacity 5, delivery d1
Output: accepted [d1], spilled nil
```

**Example 3:**

```
Input:  unbuffered queue, delivery d1
Output: accepted nil, spilled [d1]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Non-blocking send | `select` with `default` is the only way to attempt a send without committing to wait for it. |
| 2 | A one-case `select` blocks | Without `default` this is exactly `queue <- delivery`, full stop. |
| 3 | Spill as a policy | The dead-letter path is what converts "the system is saturated" into a fast answer instead of a stalled handler. |
| 4 | Unbuffered means always full | With capacity 0 and no waiting worker, every send must spill — a useful edge case to reason about. |

## Hint

The accepted path is written. Where does a delivery go when the queue has no room, and what runs in that case?

## Validate

```bash
make verify
```
