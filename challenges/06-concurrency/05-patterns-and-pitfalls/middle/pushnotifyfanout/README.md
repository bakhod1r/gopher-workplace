# Push Notification Fan-Out

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

A broadcast notification goes to every registered device token. Tokens go stale constantly — the app was uninstalled, the device was wiped — and the push gateway rejects those. A stale token must never stop the broadcast: the fan-out records it for cleanup and keeps pushing to everyone else, all under a concurrency cap the gateway enforces.

## Task

Implement the stubbed function in [pushnotifyfanout.go](pushnotifyfanout.go) so that:

1. Push to every token concurrently, with at most `limit` pushes in flight (a value below 1 means 1).
2. Record a token in `Delivered` when `push` returns nil, and in `Failed` otherwise — never abort the broadcast.
3. Sort both slices before returning.
4. Return empty (non-nil) slices when there is nothing to report.
5. Every input token appears exactly once across the two slices.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  FanOutPush(["ok-a" "gone-b"], 2, push)
Output: {Delivered:["ok-a"] Failed:["gone-b"]}
```

**Example 2:**

```
Input:  FanOutPush(["ok-b" "ok-a"], 5, push)
Output: {Delivered:["ok-a" "ok-b"] Failed:[]}
```

**Example 3:**

```
Input:  FanOutPush(nil, 2, push)
Output: {Delivered:[] Failed:[]}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Partial-failure fan-out | Not every concurrent job is fail-fast; a broadcast collects outcomes instead of cancelling siblings. |
| 2 | Counting semaphore | A buffered channel of capacity `limit`: send to acquire, receive to release. |
| 3 | Guarding shared slices | Two goroutines appending to the same slice is a race even when they append different values. |
| 4 | Sorting for determinism | Concurrent appends land in scheduler order, so sort before anyone compares the report. |

## Hint

One mutex protecting both slices is simpler and just as fast here as two. Acquire the semaphore slot before `go`, release it with `defer`.

## Validate

```bash
make verify
```
