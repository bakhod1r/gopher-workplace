# Graceful Shutdown Latch

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

The orchestrator sends SIGTERM and starts a countdown. The service must stop accepting new requests immediately, finish the ones already running, and only then exit — anything still in flight when the container is killed becomes a client-visible error.

That is two mechanisms sharing one counter. The admission side needs a check on every single request, so it must be cheap: an atomic flag, not a lock. The shutdown side needs to *wait* for the counter to reach zero, which only a condition variable can express. Both touch the same in-flight count, so the count itself stays under the mutex.

## Task

Implement the exported function(s) in [drainlatch.go](drainlatch.go) so that:

1. `NewLatch` returns an open latch with the `Cond` attached to its own mutex.
2. `Enter` refuses (counting the refusal) once `draining` is set; otherwise it increments `inflight`, tracks `peak`, counts the admission, and returns `true`.
3. `Exit` ignores a call with nothing in flight; otherwise it decrements, counts a completion, and `Broadcast`s when `inflight` reaches zero.
4. `Drain` sets the draining flag, waits in a `for` loop while `inflight > 0`, and returns the completed count. A second `Drain` returns straight away.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  l := NewLatch(); l.Enter(); l.Exit(); l.Inflight()
Output: 0
```

**Example 2:**

```
Input:  l := NewLatch(); l.Drain(); l.Enter()
Output: false   // shutdown has begun
```

**Example 3:**

```
Input:  l := NewLatch(); l.Enter(); go l.Exit(); l.Drain()
Output: 1   // blocks until the in-flight request finishes
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **atomic.Bool on the hot path** | Handlers read `Draining()` per request; an atomic load costs nothing and takes no lock. |
| 2 | **Cond for "wait until zero"** | A counter reaching a value is exactly the shape `Wait`/`Broadcast` exists for. |
| 3 | **Flag and counter together** | `Enter` reads the flag *and* bumps the counter under one lock, so nothing slips in behind the drain. |
| 4 | **Idempotent shutdown** | `Drain` twice, `Exit` too often — neither may corrupt the count or block. |
| 5 | **`for` around Wait** | Re-test `inflight > 0`; a broadcast is a hint, not a guarantee. |

## Hint

`Drain` sets the flag *while holding the mutex*. That is what makes the hand-off airtight: any `Enter` that had already passed the flag check is holding the lock ahead of you and is counted in `inflight`, and any `Enter` behind you sees the flag and is refused. There is no gap.

## Validate

```bash
make verify
go test -race ./...
```
