# Bytes Meter

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The egress proxy counts forwarded bytes for billing. Connection goroutines add to the counter on every write; a ticker rolls the window over, banking what accumulated and restarting from zero. The counter is a plain `int64` accessed through `sync/atomic` so the data path stays lock-free.

The code in [bytesmeter.go](bytesmeter.go) compiles and bills correctly whenever the roll happens between bursts. Roll during live traffic and bytes vanish. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Roll` so that:

1. Reading the window and resetting it happen as one atomic step.
2. Every byte ends up either in the open window or in the billed total — none are lost.
3. The counter stays a plain `int64` accessed through `sync/atomic`; do not add a mutex.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
m.Add(50); m.Roll()   => 50
```

**Example 2:**

```
m.Add(50); m.Roll(); m.Total()   => 0
```

**Example 3:**

```
m.Roll()   => 0   // empty window
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`atomic.SwapInt64`** | Reads the old value and installs the new one in one instruction — exactly a window roll. |
| 2 | **Read-then-write is two steps** | Additions that land between the read and the reset are erased. |
| 3 | **Mixed access is a data race** | A plain `m.total = 0` against concurrent `AddInt64` is a race the detector reports. |
| 4 | **Conservation as an assertion** | `billed + open == forwarded` is the invariant that exposes silent loss. |

## Hint

`Roll` has to do two things to one word. Is there a single atomic operation that does both?

## Validate

```bash
make verify
go test -race ./...
```
