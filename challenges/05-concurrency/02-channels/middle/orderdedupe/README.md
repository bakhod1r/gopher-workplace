# Order Event Deduplication

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

The order bus guarantees at-least-once delivery, so a broker retry replays events the consumer already handled. The projection downstream is not idempotent, so a dedupe stage sits in front of it, remembering the IDs it has forwarded and dropping the replays.

## Task

Implement the stubbed function in [orderdedupe.go](orderdedupe.go) so that:

1. The first arrival of each event ID is forwarded.
2. Any later arrival of the same ID is dropped, adjacent or not.
3. Output order matches first-arrival order.
4. The returned channel is closed once `in` is drained, and the empty string counts as a normal ID.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  o1,o2,o1
Output: o1 o2
```

**Example 2:**

```
Input:  o1,o1,o1
Output: o1
```

**Example 3:**

```
Input:  (closed, empty)
Output: (nothing)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Stage-local state | The `seen` map lives inside the goroutine, so exactly one goroutine touches it — no mutex, no race. |
| 2 | `range` plus `defer close(out)` | The two halves of the same contract: end when the upstream ends, and tell downstream you did. |
| 3 | Dropping without blocking | A suppressed event is a `continue` — no send, so no wait for the consumer. |
| 4 | Unbuffered means streaming | Values pass through one at a time; the stage never accumulates the stream in memory. |

## Hint

One goroutine, one `map[string]bool` declared inside it, `range` the input, `continue` on a hit, otherwise mark and send. `defer close(out)` on the way in.

## Validate

```bash
make verify
```
