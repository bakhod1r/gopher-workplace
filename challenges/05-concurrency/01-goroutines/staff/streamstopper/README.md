# Stream Stopper

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The ingest drain has a stop flag: when the sink rejects a record, every worker is supposed to stop taking new ones. It works on a laptop. In production, with 32 workers on a 96-core host, the drain sometimes keeps going for tens of thousands of records after the sink said stop — and the CI job that added `-race` to the pipeline started failing on this package the same week.

The code in [streamstopper.go](streamstopper.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DrainStream` so that:

1. Reading and writing the stop flag is properly synchronised — `go test -race` must be clean, which is the graded constraint at 200,000 records and 32 workers.
2. Once a worker sets the flag, the others observe it and stop handling records.
3. The single-worker behaviour is unchanged: the drain stops on exactly the record that rejected.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
DrainStream(records, 4, alwaysOK)    => len(records)
```

**Example 2:**

```
DrainStream(records, 4, stopsAtHalf) => about half of them
```

**Example 3:**

```
DrainStream(nil, 4, alwaysOK)        => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Visibility is not automatic** | Without a happens-before edge nothing obliges one goroutine's write to ever become visible to another's read. |
| 2 | **The compiler may hoist the load** | A plain flag read in a loop can legally be read once and cached in a register, so the loop never sees the change at all. |
| 3 | **`atomic.LoadInt32` / `StoreInt32`** | The minimum correct form for a shared flag: it creates the ordering edge and tells the compiler the value can change underneath it. |
| 4 | **Racy flags are still races** | "It is only a bool, the worst case is one extra record" is not a thing the memory model offers. A racy program has no defined behaviour. |

## Hint

Every worker reads this variable on every record and one of them writes it. Name the edge that orders those two events.

## Validate

```bash
make verify
go test -race ./...
```
