# Dead-Letter Queue Router

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The job consumer pulls messages off a queue and hands each to a handler. Some messages are poison — a schema the handler cannot parse, a tenant that no longer exists — and retrying them forever would wedge the queue. The consumer therefore routes them to a dead-letter queue for a human, and keeps acknowledging everything else. Both destinations are read by their own collector so a burst of poison cannot stall the healthy path.

## Task

Implement the stubbed function in [deadletterrouter.go](deadletterrouter.go) so that:

1. Drain the queue with `workers` handler goroutines (a count below 1 means 1).
2. Send successes to an acks channel and failures to a dead-letter channel.
3. Read both channels with their own collector goroutines, running while the handlers are still working.
4. Return both slices sorted; every job appears in exactly one of them.
5. Return empty (non-nil) slices for an empty queue.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  RouteJobs(["a" "poison-b"], 2, handle)
Output: {Acked:["a"] DeadLettered:["poison-b"]}
```

**Example 2:**

```
Input:  RouteJobs(["c" "a" "b"], 3, handle)
Output: {Acked:["a" "b" "c"] DeadLettered:[]}
```

**Example 3:**

```
Input:  RouteJobs(nil, 2, handle)
Output: {Acked:[] DeadLettered:[]}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Routing by outcome | Two output channels keep the success path and the failure path independent. |
| 2 | Concurrent collectors | Each output needs its own reader; one reader alternating between them re-couples them. |
| 3 | One closer, two closes | `wg.Wait()` for the handlers, then close *both* outputs from that single goroutine. |
| 4 | Waiting for the collectors | The report may only be read after both collector goroutines have returned. |

## Hint

Three WaitGroups is one too many: use one for the handler pool and one for the two collectors. The closer goroutine sits between them.

## Validate

```bash
make verify
```
