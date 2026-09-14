# Double-Buffered Metric Windows

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Request handlers increment counters constantly; a background exporter ships them upstream once a minute. The exporter must not stop the world to read them, and — more importantly — it must not lose an increment that arrives while it is reading.

The standard answer is double buffering. Recorders write into whichever window is *current*; the exporter atomically swaps a fresh, empty window into place and then owns the old one outright. Nobody waits for anyone, and the exporter's slow work happens on a buffer no recorder can reach.

Except one recorder can. A goroutine that loaded the window pointer a nanosecond before the swap will lock that window a nanosecond *after* the exporter finished with it — and its increment lands in a buffer nobody will ever read again. Closing that hole is the real content of this puzzle.

## Task

Implement the exported function(s) in [metricflush.go](metricflush.go) so that:

1. `NewCollector` stores a fresh window in the atomic pointer.
2. `Record` ignores a non-positive `n`, then loops: load the current window, lock it, and if it has been `closed` since the load, unlock and retry against the new one; otherwise add to the counter, unlock, and count the total.
3. `Flush` swaps in a fresh window, counts the flush, then locks the old window, marks it `closed`, and returns a **copy** of its counters.
4. Totals from `Recorded` are cumulative across windows; `Flush` on an untouched collector returns an empty map.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  c := NewCollector(); c.Record("hits", 3); c.Record("hits", 4); c.Flush()
Output: map[hits:7]
```

**Example 2:**

```
Input:  c.Flush() called twice in a row
Output: the second returns an empty map — the window was rotated
```

**Example 3:**

```
Input:  c.Record("hits", 1); c.Flush(); c.Record("hits", 2); c.Recorded()
Output: 3   // per-window counters reset; the running total does not
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **atomic.Pointer[T].Swap** | Replaces the pointer and hands you the old one in a single indivisible step. |
| 2 | **Double buffering** | Writers and the reader work on different objects, so neither waits for the other. |
| 3 | **The Load/Lock gap** | The pointer you loaded may be stale by the time you lock it; a `closed` flag plus a retry loop is the fix. |
| 4 | **Per-object mutex** | Each window carries its own lock, so a swap does not have to stop recorders. |
| 5 | **Copy before returning** | The flushed map must not alias a buffer that could still be locked and read. |

## Hint

`Flush` marks the window closed *while holding that window's mutex*. That is what makes the hand-off airtight: a recorder is either already inside the lock (its increment is copied out) or it is behind you and will see `closed` and retry. There is no third case.

## Validate

```bash
make verify
go test -race ./...
```
