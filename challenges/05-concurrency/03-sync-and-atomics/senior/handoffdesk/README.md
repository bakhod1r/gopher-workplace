# Hand-off Desk

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Intake drops parcels on the desk; fulfilment workers collect them. Between batches the desk is empty and the workers park on a condition variable — the normal state for most of the shift.

The code in [handoffdesk.go](handoffdesk.go) compiles, drains a stocked desk perfectly, and kills the process the moment a worker arrives before the parcels do. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Collect` so that:

1. `Cond.Wait` is only ever called while the caller holds the condition's lock.
2. A worker that finds the desk empty parks and is woken by the next `Drop`.
3. Parcels come out in FIFO order and none are lost or double-collected.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
d.Drop("a"); d.Drop("b"); d.Collect(); d.Collect()   => "a", then "b"
```

**Example 2:**

```
worker parks at an empty desk; d.Drop("late")   => worker returns "late"
```

**Example 3:**

```
d.Drop("a"); d.Collect(); d.Len()   => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Wait` requires `L` held** | It calls `L.Unlock()` internally; with no lock held that is a fatal error. |
| 2 | **Atomic park** | Releasing the lock and sleeping must be one step, or the wake-up can land in the gap. |
| 3 | **Predicate under the lock** | Checking the condition, then dropping the lock, then sleeping is the classic lost wake-up. |
| 4 | **The canonical shape** | `Lock`; `for !cond { Wait() }`; act; `Unlock`. Nothing in between. |

## Hint

Trace which goroutine holds `d.mu` at the instant `d.cond.Wait()` is called.

## Validate

```bash
make verify
go test -race ./...
```
