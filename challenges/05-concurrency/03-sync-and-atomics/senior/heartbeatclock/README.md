# Heartbeat Clock

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Every worker in the fleet beats into a shared monitor while the health endpoint reads the totals to decide whether the service is up. The counters are plain `int64` fields updated through `sync/atomic` — deliberately, because a mutex on this path would serialise the entire fleet.

The code in [heartbeatclock.go](heartbeatclock.go) compiles and reports the right numbers in every single-threaded test. Under `-race` with the health endpoint polling, it fails. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Beats` so that:

1. Reading the counter is safe while other goroutines are incrementing it.
2. The counters stay plain `int64` fields accessed through `sync/atomic` — do not add a mutex.
3. The totals are exact after the writers finish.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
m.Beat(); m.Beats()   => 1
```

**Example 2:**

```
m.Beat(); m.Miss(); m.Healthy()   => true
```

**Example 3:**

```
NewMonitor().Beats()   => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Atomicity is a property of the access** | A field is not "atomic"; each individual read and write must be. |
| 2 | **Mixed access is a data race** | One plain read against concurrent atomic writes is a race by definition, even on a 64-bit word. |
| 3 | **`atomic.LoadInt64`** | The read half of the protocol; it also carries the memory ordering the writer's `Add` established. |
| 4 | **`-race` as the oracle** | The value usually *looks* right; only the detector states the fault plainly. |

## Hint

Compare the two reader methods on this type, line for line.

## Validate

```bash
make verify
go test -race ./...
```
