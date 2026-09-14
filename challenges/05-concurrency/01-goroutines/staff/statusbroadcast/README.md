# Status Broadcast

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The fleet dashboard polls every node in parallel and streams the status lines back through one channel. The collector `range`s over that channel, so somebody has to close it. Whoever wrote this made every poller close it on its way out — which works perfectly for a one-node fleet and takes the process down on a two-node one.

The code in [statusbroadcast.go](statusbroadcast.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `CollectStatuses` so that:

1. The channel is closed exactly once, after the last sender has finished.
2. Every node's status is collected exactly once, for a 50,000-node fleet — the graded constraint.
3. The collector's `range` still terminates: no leaked goroutines, no deadlock.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
CollectStatuses([]string{"a", "b"}, poll) => 2 status lines
```

**Example 2:**

```
CollectStatuses(nil, poll)                => []
```

**Example 3:**

```
CollectStatuses([]string{"a"}, poll)      => 1 status line
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Who owns a channel** | The closer is the party that knows no send can follow. With a fan-in, no individual sender knows that. |
| 2 | **`close` is not idempotent** | A second `close` panics, and a send on a closed channel panics — neither is recoverable from another goroutine. |
| 3 | **`WaitGroup` + closer goroutine** | The idiom: senders `Done`, one extra goroutine `Wait`s and then closes, and the collector ranges to completion. |
| 4 | **Why the closer must not block the collector** | Calling `wg.Wait()` on the collecting goroutine before the range deadlocks — the senders cannot finish until someone receives. |

## Hint

Exactly one goroutine may close this channel. Which one is in a position to know that every send has already happened?

## Validate

```bash
make verify
go test -race ./...
```
