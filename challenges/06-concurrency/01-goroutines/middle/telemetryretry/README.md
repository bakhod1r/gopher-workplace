# Telemetry Retry

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

The agent flushes its telemetry buffer to several sinks — Kafka, S3, Loki — on every tick. A sink that is momentarily busy should be retried by its own goroutine, not by the tick loop, so that one slow sink never delays the others. Operations charts the attempt counts per sink, so each sink's number must land in its own slot.

## Task

Implement the exported function(s) in [telemetryretry.go](telemetryretry.go) so that:

1. Pre-allocate the result slice with `make([]int, len(sinks))` — index `i` belongs to sink `i` and to nobody else.
2. Flush each sink in its own goroutine, joined with a `sync.WaitGroup`.
3. Inside the goroutine, retry from attempt 1 up to `maxAttempts`, stopping at the first nil error.
4. Record the attempt number actually consumed in `used[i]`.
5. Attempt nothing and return all zeroes when `maxAttempts <= 0`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  FlushSinks([]string{"kafka", "s3"}, 3, send)   // both accept immediately
Output: [1 1]
```

**Example 2:**

```
Input:  FlushSinks([]string{"kafka", "s3"}, 3, send)   // s3 busy until attempt 2
Output: [1 2]
```

**Example 3:**

```
Input:  FlushSinks([]string{"kafka", "s3"}, 3, send)   // s3 never accepts
Output: [1 3]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Per-index result slots** | Distinct indices of one slice may be written concurrently without a lock — no two goroutines touch the same word. |
| 2 | **Retry inside the worker** | The retry loop lives in the goroutine, so a sink's backoff costs nobody else any latency. |
| 3 | **`sync.WaitGroup`** | `Add` before `go`, `defer wg.Done()` first line inside. |
| 4 | **Guard clauses before the fan-out** | `maxAttempts <= 0` returns before a single goroutine is spawned. |

## Hint

`used[i] = attempt` before the call rather than after it — then the slot already holds the right number on the path where the last attempt fails and the loop simply ends.

## Validate

```bash
make verify
```
