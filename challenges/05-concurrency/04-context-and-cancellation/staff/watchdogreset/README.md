# Watchdog Reset

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The watchdog kills a streaming connection that has gone quiet. "Quiet" means no heartbeat for `idle` — the point is to notice a peer that has silently vanished, which TCP will not report for many minutes.

A connection that keeps heartbeating is healthy no matter how long it has been open. Long-lived streams are the normal case here, and killing one that is still talking cuts the customer's `tail -f` mid-line.

The code in [watchdogreset.go](watchdogreset.go) compiles, kills silent connections and respects the parent context. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Heartbeat` so that:

1. A connection that never heartbeats is killed after `idle`.
2. A connection heartbeating every `idle/4` survives indefinitely.
3. A connection that heartbeats and then goes quiet is still killed.
4. The parent context and `Stop` still end the watchdog, and 2_000 stopped watchdogs release everything.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
no heartbeat, idle = 30ms      => context cancelled after ~30ms
```

**Example 2:**

```
heartbeat every idle/4          => stays alive
```

**Example 3:**

```
heartbeats, then silence        => cancelled after ~idle of silence
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Idle timeout vs total timeout** | One measures silence and restarts; the other measures the whole connection. |
| 2 | **`time.AfterFunc` + `Reset`** | `Reset` moves the deadline forward; that is the entire mechanism of a watchdog. |
| 3 | **Liveness is a moving window** | Every heartbeat redefines "too long since we last heard anything". |
| 4 | **Guarded state** | The timer is touched from the connection's goroutine and the timer's own — hence the mutex. |

## Hint

The timer is armed once, in the constructor. What is supposed to happen to it when a heartbeat arrives?

## Validate

```bash
make verify
go test -race ./...
```
