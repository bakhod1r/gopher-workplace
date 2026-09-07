# Read-Mostly Route Table

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

The route table is written by the control plane a few times a second and read by the data plane on every single request. That ratio is the whole design brief: readers must be able to run at the same time as each other, and only a writer may exclude them. A plain `sync.Mutex` is correct here and still wrong — it turns thirty-two concurrent lookups into a queue of thirty-two.

`sync.RWMutex` gives the two modes: `RLock` for anything that only observes, `Lock` for anything that changes the map.

The second half of the brief is `Snapshot`. Handing back the table's own map is not a snapshot — it is a live view of memory that writers are still mutating, which is a data race in every caller and a way for a caller to edit the routing table by accident. A snapshot is a copy, taken under the read lock, that belongs to whoever asked for it.

## Task

Implement the exported function(s) in [routetable.go](routetable.go) so that:

1. `NewTable` initialises the map.
2. `Update` and `Remove` take the **write** lock.
3. `Lookup` takes the **read** lock, so concurrent lookups do not exclude each other.
4. `Snapshot` copies every entry into a fresh map under the read lock and returns the copy.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  t.Update("10.0.0.0/8", "hop-a"); t.Lookup("10.0.0.0/8")
Output: "hop-a", true
```

**Example 2:**

```
Input:  s := t.Snapshot(); delete(s, "10.0.0.0/8"); t.Lookup("10.0.0.0/8")
Output: "hop-a", true   // the caller edited its own copy
```

**Example 3:**

```
Input:  s := t.Snapshot(); t.Update("c", "hop-c"); s["c"]
Output: missing   // a snapshot is of the moment it was taken
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.RWMutex`** | Many readers or one writer — never both, never two writers. |
| 2 | **Read-mostly workloads** | Choosing `RLock` on the hot path is a throughput decision, not a style one. |
| 3 | **Returning a map is returning a reference** | The caller then shares the table's memory with every writer. |
| 4 | **Copy under the lock** | The copy must be built while the read lock is held, or it races with a write mid-copy. |
| 5 | **`defer` unlocking** | Every path out of the function, including a panic, must release the lock. |

## Hint

`Lookup` and `Snapshot` both only observe, so both take `RLock`. The difference is what they hand back: `Lookup` returns a string, which is already a copy; `Snapshot` must build one.

## Validate

```bash
make verify
go test -race ./...
```
