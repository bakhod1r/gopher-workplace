# Read-Mostly Routing Table

## Intuition

`sync.RWMutex` is two locks in one: an exclusive one for writers and a shared one for readers. Calling `Lock` on the read path takes the exclusive door, so every request queues behind every other request — the table is correct and the fleet is single-threaded through this one function.

## Approach

1. Classify the operation: `Lookup` only reads `t.routes`.
2. Use the shared door: `RLock`/`RUnlock`.
3. Leave `Install` on `Lock`, since a table swap must exclude everyone.

## Solution

```go
func (t *Table) Lookup(host string) (string, bool) {
	// CHANGE CODE BELOW THIS LINE
	t.mu.RLock()
	defer t.mu.RUnlock()
	// CHANGE CODE ABOVE THIS LINE
	...
}
```

## Walkthrough

The concurrency test holds two goroutines inside `Lookup` at the same time. With `Lock`, the second one cannot enter until the first leaves, so it never arrives and the test reports that lookups exclude each other. With `RLock`, both are admitted, and under the pressure test the readers scale with the cores while the writer still gets exclusive access for each `Install` — every one of the 100_000 lookups sees a complete table, and `-race` stays quiet because the writer's swap is properly excluded.

## Pitfalls

- Switching `Install` to `RLock` as well: two writers could then swap concurrently, and readers would see a torn table.
- Dropping the lock entirely and relying on "map reads are safe": concurrent map read and write is a fatal runtime error, not a benign race.
- Reaching for `RWMutex` on a write-heavy path, where its bookkeeping makes it slower than `sync.Mutex`.
- Holding the read lock while calling out to slow code; readers block the next writer, and in Go a pending writer blocks later readers.
