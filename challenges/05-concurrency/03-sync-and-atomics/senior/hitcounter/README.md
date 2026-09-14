# Hit Counter

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The edge cache tallies hits per key. There are many keys, the key set barely changes, and the tallies are updated on every single request — the workload `sync.Map` is designed for, where the map itself is written only when a new key first appears.

The code in [hitcounter.go](hitcounter.go) compiles, is free of data races, and under-counts by tens of thousands of hits a minute. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Hit` so that:

1. Every hit is counted, including under 32 goroutines hammering the same key.
2. The map is written only when a key is first seen.
3. `Count` on an unseen key still returns 0.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c.Hit("/api"); c.Hit("/api"); c.Count("/api")   => 2
```

**Example 2:**

```
c.Count("/never-seen")   => 0
```

**Example 3:**

```
32 goroutines × 256 hits over 4 keys; c.Total()   => 8192
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.Map` is per-operation safe** | Each `Load` and `Store` is atomic; a `Load` *then* a `Store` is not. |
| 2 | **Read-modify-write** | Two goroutines can read the same value and both store `n+1`, losing an increment. |
| 3 | **`LoadOrStore`** | Installs a value only if absent and hands back the winner — the map write happens once per key. |
| 4 | **Mutable value, immutable slot** | Store a pointer to an atomic counter, then mutate *that*; the map entry never changes again. |

## Hint

The race detector stays silent here. Count what a lost update looks like: two goroutines, one key, both reading 7.

## Validate

```bash
make verify
go test -race ./...
```
