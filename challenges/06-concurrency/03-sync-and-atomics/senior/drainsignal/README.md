# Drain Signal

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

On shutdown the process stops accepting new work and waits for in-flight requests to finish. Several subsystems wait on that same drain: the HTTP server before closing listeners, the metrics flusher before its final push, and the supervisor before exiting.

The code in [drainsignal.go](drainsignal.go) compiles and shuts down cleanly on a laptop where only one thing is waiting. In production the process hangs at shutdown until the orchestrator SIGKILLs it. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Done` so that:

1. When the last in-flight request retires, **every** waiter is released.
2. Retiring a request while others are still in flight releases nobody.
3. `Wait` on an already-drained drain returns immediately.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
d.Begin(); d.Done(); d.Inflight()   => 0
```

**Example 2:**

```
4 subsystems wait; last request finishes   => all 4 released
```

**Example 3:**

```
NewDrain().Wait()   => returns immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Signal` wakes one** | With N waiters, N−1 sleep through the event. |
| 2 | **Terminal states need `Broadcast`** | `inflight == 0` is true for every waiter at once and never becomes false again. |
| 3 | **No second chance** | Nothing will ring the bell again, so the missed waiters are stuck for good. |
| 4 | **Bounded waits in tests** | The suite reports "only 1 of 4 released" rather than hanging. |

## Hint

Count the waiters the state change satisfies, then count the ones your wake-up call reaches.

## Validate

```bash
make verify
go test -race ./...
```
