# Read-Mostly Route Table

## Intuition

A mutex answers "may two goroutines be in here at once?" with a flat no. For a table read millions of times per write, that answer is far too strong: two lookups cannot interfere with each other, because neither of them changes anything. `sync.RWMutex` splits the question in two — `RLock` for observers, who may share, and `Lock` for mutators, who may not.

The subtle part is `Snapshot`. It feels like a read, and it is — but its *result* outlives the lock. Return `t.routes` itself and the caller walks away holding the very map the control plane is still writing to; the read lock protected the return statement and nothing after it. Every subsequent read by that caller races with every write, and any edit they make lands in the live routing table.

So the rule is not "hold the lock while reading" but "nothing that escapes the lock may still point at protected memory". A copy satisfies that. Strings do too, which is why `Lookup` needs no extra care — a `string` is already an immutable value.

## Approach

1. `NewTable`: allocate the map.
2. `Update` / `Remove`: `t.mu.Lock()` with a deferred unlock, then write.
3. `Lookup`: `t.mu.RLock()` with a deferred unlock, then the two-value map read.
4. `Snapshot`: `t.mu.RLock()`, `make` a map sized `len(t.routes)`, copy each entry, return the copy.

## Solution

```go
func NewTable() *Table {
	return &Table{routes: make(map[string]string)}
}

func (t *Table) Update(prefix, nextHop string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.routes[prefix] = nextHop
}

func (t *Table) Remove(prefix string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.routes, prefix)
}

func (t *Table) Lookup(prefix string) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	hop, ok := t.routes[prefix]
	return hop, ok
}

func (t *Table) Snapshot() map[string]string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make(map[string]string, len(t.routes))
	for prefix, hop := range t.routes {
		out[prefix] = hop
	}
	return out
}
```

## Walkthrough

- `TestUpdateAndLookup` and `TestRemove` pin the plain semantics: re-announcement replaces, withdrawal of an unknown prefix is a no-op.
- `TestSnapshotBelongsToTheCaller` checks the copy in both directions — the caller's edits must not reach the table, and the table's later writes must not reach an already-taken snapshot. Returning the internal map fails both halves.
- `TestConcurrentReadersAndWriters` is the graded constraint: eight writers churning routes against thirty-two readers looking up and snapshotting. Under `-race` a shared internal map is reported directly rather than left to chance.
- The bounded wait means a lock mistake that deadlocks is reported as a failure with a message, not as a hung test binary.

## Pitfalls

- Returning `t.routes` from `Snapshot` — the defect this puzzle exists for.
- `sync.Mutex` everywhere: correct, and it serialises the read path the design was built to keep parallel.
- `RLock` around a write: `RWMutex` will not stop you, and concurrent map writes crash the process outright.
- Copying the map *after* releasing the read lock, or building the result outside the lock — the copy then races with a writer partway through.
- Recursive `RLock` while a writer is waiting: Go's `RWMutex` blocks new readers once a writer queues, so a read lock taken twice on one goroutine can deadlock.
