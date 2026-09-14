# Grace Period

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

`Shutdown` drains in-flight handlers so their requests get responses. The orchestrator's patience is finite: if the process has not exited by the end of the grace period it is SIGKILLed, and that drops *every* in-flight request — not just the one that was stuck.

So the drain is bounded. Wait up to `grace`, then report that it did not finish and let the caller exit deliberately, having logged which requests it abandoned.

The code in [graceperiod.go](graceperiod.go) compiles and drains healthy handlers correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Shutdown` so that:

1. Handlers that finish are all drained, and `Shutdown` returns `nil`.
2. `Shutdown` returns as soon as the drain completes — the grace period is a limit, not a sleep.
3. A handler that never finishes makes `Shutdown` return `ErrDrainTimeout` after about `grace`.
4. Healthy handlers still finish in that case, and a second `Shutdown` is harmless.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
200 handlers that stop  => nil
```

**Example 2:**

```
one stuck handler, grace 50ms  => ErrDrainTimeout after ~50ms
```

**Example 3:**

```
everything drained in 1ms, grace 2s  => returns after ~1ms
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`WaitGroup.Wait` has no timeout** | It waits forever by design; bounding it is the caller's job. |
| 2 | **Wait in a goroutine, select on a channel** | The standard way to give any blocking wait a deadline. |
| 3 | **Grace periods are budgets** | Exceeding one turns a partial failure into a total one. |
| 4 | **Report what happened** | The caller needs to know whether it drained or gave up. |

## Hint

`wg.Wait()` returns when the counter hits zero. What is supposed to happen when it does not hit zero in time?

## Validate

```bash
make verify
go test -race ./...
```
