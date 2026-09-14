# Log Tail Broadcast

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

One log tail feeds several subscribers at once: the archive writer, the live viewer in the browser, the anomaly detector. Each has a different speed, and a channel shared between them would deliver each line to whichever one asked first. Broadcast means *every* subscriber sees *every* line — which needs a channel per subscriber, and enough buffer that the slowest one does not stall the tail.

## Task

Implement the stubbed function in [logbroadcast.go](logbroadcast.go) so that:

1. Give every subscriber its own channel and its own consumer goroutine.
2. Publish every line to every subscriber, in stream order.
3. Return a map from subscriber to the lines it wrote, in order; every subscriber has an entry, empty (non-nil) if it wrote nothing.
4. Closing `done` stops the publisher and every subscriber with no goroutine left blocked.
5. Return an empty map when there are no subscribers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  BroadcastLog(open done, ["l1"], ["archive" "live"], write)
Output: {"archive":["archive<l1"] "live":["live<l1"]}
```

**Example 2:**

```
Input:  BroadcastLog(open done, nil, ["archive"], write)
Output: {"archive":[]}
```

**Example 3:**

```
Input:  BroadcastLog(closed done, ["l1" "l2"], ["archive" "live"], write)
Output: {"archive":[] "live":[]}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Broadcast vs distribute | One shared channel *splits* the stream between readers; a channel per reader *copies* it to all of them. |
| 2 | Head-of-line blocking | With unbuffered per-subscriber channels the publisher runs at the speed of the slowest consumer. |
| 3 | Per-subscriber buffer | Sizing the buffer to the stream decouples the publisher completely — at the cost of memory. |
| 4 | Map written once | Fill the result map before launching, then let each consumer write only its own slot under a lock. |

## Hint

Publisher: for each line, send to every subscriber channel with a `select` on `done`. Close all of them when the stream ends.

## Validate

```bash
make verify
```
