# Replica Lag Gauges

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every read replica reports how far it trails the primary, and the routing layer reads those numbers on every query to decide whether a replica is fresh enough to serve it. Reporters are independent — one goroutine per replica, each writing only its own key — while readers scan across all of them.

That shape is what `sync.Map` was built for: a large key set where each key belongs to one writer, and where a global mutex would make unrelated replicas queue behind each other for no reason. Store `*atomic.Int64` values rather than plain `int64`s and a lag update becomes a single atomic store into a gauge the map already holds — no second `Store` into the map, no allocation, no contention.

## Task

Implement the exported function(s) in [replicalag.go](replicalag.go) so that:

1. `Report` ignores an empty replica name, uses `LoadOrStore` with a `new(atomic.Int64)` to find-or-create the gauge, `Store`s the lag into it, and counts the report.
2. `Lag` returns `0, false` for a replica that has never reported, otherwise the gauge's current value and `true`.
3. `Laggards` uses `Range` to collect every replica whose lag is **strictly** greater than the threshold, and returns them sorted by name — never nil, even when empty.

The `Monitor` zero value must work: there is no constructor.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  var m Monitor; m.Report("r1", 40); m.Lag("r1")
Output: 40, true
```

**Example 2:**

```
Input:  m.Report("r1", 10); m.Report("r2", 90); m.Laggards(50)
Output: ["r2"]
```

**Example 3:**

```
Input:  m.Report("r1", 90); m.Report("r1", 1); m.Laggards(50)
Output: []   // the replica caught up
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.Map** | Usable at its zero value; built for disjoint keys touched by many goroutines. |
| 2 | **LoadOrStore** | Find-or-create in one atomic step — several goroutines racing on a new key all get the *same* gauge. |
| 3 | **Pointer values in a map** | Storing `*atomic.Int64` means updating a lag never touches the map at all. |
| 4 | **Range is a snapshot-ish scan** | It sees a consistent view of each entry but not of the map as a whole; that is fine for a gauge sweep. |
| 5 | **Type assertions** | `sync.Map` deals in `any`; every read comes back needing `.(*atomic.Int64)`. |

## Hint

`LoadOrStore` returns the value that is actually in the map — yours if you won, someone else's if you lost. Always use the returned value and discard the one you constructed; storing into your own losing copy is a silent no-op.

## Validate

```bash
make verify
go test -race ./...
```
