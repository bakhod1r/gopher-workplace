# One Slow Observer Blocks Them All

**Level:** staff  
**Topic:** 12-design-patterns-in-go — observer

## Context

`Notify` is documented as a concurrent fan-out: independent sinks — metrics, audit
log, webhook — each get the event, and the publisher waits for all of them. In
production, publish latency is the **sum** of the sinks' latencies, so the webhook's
50 ms is charged to every other observer, and adding a sink makes every publish
slower.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[observerslowbug.go](observerslowbug.go). Find it and fix it.

Delivery must be concurrent, and `Notify` must still return only once **every**
observer has been called. The graded test runs **under the race detector**
(`make test` passes `-race`): eight observers sleeping 50 ms each must complete in
well under 200 ms, and every observer must receive every event exactly once.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
8 observers, each sleeping 50ms
s.Notify("x")

Want: about 50ms
Got:  407ms
```

**Example 2:**

```
4 observers that sleep, then record they finished
s.Notify("x")
Output: all four have finished when Notify returns      // must stay true
```

**Example 3:**

```
16 goroutines each calling Notify on 4 observers
Output: 64 deliveries, no races
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | Fan-out is a delivery policy: serial is simplest, concurrent is what independent sinks want. |
| 2 | **sync.WaitGroup** | `Add` before the goroutine starts, `Done` deferred inside it, `Wait` before returning. |
| 3 | **Snapshot then deliver** | The observer list is already copied under the lock, so the goroutines touch no shared state. |
| 4 | **Latency vs throughput** | Serial delivery makes publish latency the sum; concurrent makes it the maximum. |
| 5 | **Time-graded tests** | A generous ceiling (4× one observer's delay) distinguishes serial from concurrent without being flaky. |
| 6 | **Race-free fan-out** | Observers run on different goroutines, so anything they share is their own problem — but the subject must not add races of its own. |

## Hint

The snapshot exists so that delivery can leave the lock behind. It can leave the
calling goroutine behind too.

## Validate

```bash
make verify
```
