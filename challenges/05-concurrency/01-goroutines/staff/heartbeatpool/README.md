# Heartbeat Pool

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

One reporter goroutine per monitored node pushes heartbeats into a shared channel that the health service drains. The service does not always finish draining: it restarts, it hits an error, it walks away mid-stream. Teardown has to survive that — `Stop` must bring every reporter down and return, whether or not anyone is still reading.

The code in [heartbeatpool.go](heartbeatpool.go) compiles and checks the stop signal before every send. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `report` so that:

1. Beats reach a draining consumer as before, never more than `perNode` per node.
2. `Stop` returns even when nobody is draining and every reporter is mid-send.
3. `Stop` is idempotent — the second call is harmless.
4. 20 rounds of 100 reporters leak no goroutines.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
p := NewPool(8, 50); drain p.Beats() to close  => at most 50 beats per node
```

**Example 2:**

```
p := NewPool(64, 1000); read 10 beats; p.Stop()  => returns, every reporter exited
```

**Example 3:**

```
p.Stop(); p.Stop()  => second call is a no-op
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-then-act on channels** | A poll of `done` says what was true *before* the send, not during it. |
| 2 | **Unbuffered send blocks** | A send parks the goroutine until a receiver shows up — possibly forever. |
| 3 | **`select` with a cancel arm** | Cancellation must be one of the arms of the blocking operation itself. |
| 4 | **`sync.Once` teardown** | Idempotent shutdown: close, wait, close the output — exactly once. |

## Hint

The stop check and the send are two separate steps. What happens to a reporter that passes the check one instant before the last consumer disappears?

## Validate

```bash
make verify
go test -race ./...
```
