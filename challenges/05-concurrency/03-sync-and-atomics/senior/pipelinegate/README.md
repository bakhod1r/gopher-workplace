# Pipeline Gate

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Ingest workers pass through an admission gate: they may enter only while the gate is un-paused *and* a credit is available. The scheduler grants credits in bursts, and pauses the gate for the duration of a downstream maintenance window. Both events broadcast on the same condition variable, because both can change whether a worker may proceed.

The code in [pipelinegate.go](pipelinegate.go) compiles and admits workers correctly whenever a grant is what woke them. Resume the gate with no credits, though, and workers walk straight through into a negative balance. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Acquire` so that:

1. A worker proceeds only when the gate is un-paused **and** `credits > 0`.
2. A wake-up that does not satisfy that predicate sends the worker back to sleep.
3. `Acquire` returns the remaining credits, which is never negative.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
g.Grant(2); g.Acquire()   => 1
```

**Example 2:**

```
g.Pause(); g.Grant(1); /* worker parks */ g.Resume()  => worker admitted, returns 0
```

**Example 3:**

```
/* worker parks with 0 credits */ g.Pause(); g.Resume()  => worker stays parked
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Cond.Wait` in a loop** | `Wait` returning means "something changed", never "your condition holds". |
| 2 | **Broadcast wakes everybody** | Several waiters race for one credit; all but one must re-check and park again. |
| 3 | **Predicate ownership** | The predicate is re-evaluated under the same mutex `Wait` re-acquires. |
| 4 | **Bounded waits in tests** | A lost wake-up is asserted with a deadline, so the failure is a message, not a hang. |

## Hint

`Wait` re-acquires the lock before it returns — and by then the world may have moved on again. What is the only safe thing to do with the predicate at that moment?

## Validate

```bash
make verify
go test -race ./...
```
