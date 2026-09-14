# Hysteresis Backpressure Gate

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

An ingestion pipeline needs backpressure: once too much work is in flight, producers must stop feeding it. A plain semaphore does this by admitting a new item every time one completes — and under sustained overload that means the pipeline sits permanently at the limit, flapping between "full" and "one slot free" thousands of times a second, waking a producer for each.

Real pipelines use two watermarks instead. At the **high** watermark the gate shuts. It does not reopen at the next completion; it stays shut until the depth has drained back to the **low** watermark, and then releases everyone at once. That is hysteresis, and it turns a constant trickle of wake-ups into occasional batches.

## Task

Implement the exported function(s) in [backpressuregate.go](backpressuregate.go) so that:

1. `NewGate` clamps `high` to at least 1 and `low` into `0..high`, then attaches the `Cond` to the gate's own mutex.
2. `Admit` waits while the gate is shut and open for business, returns `false` if closed, otherwise increments the depth, updates `peak`, and sets `shut` once the depth reaches `high`.
3. `Release` ignores a depth of zero, decrements otherwise, and — only if the gate is shut **and** the depth has fallen to `low` or below — clears `shut` and `Broadcast`s.
4. `Close` is idempotent, sets `closed`, and `Broadcast`s so no producer is left parked.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  g := NewGate(4, 2); g.Admit(); g.Admit(); g.Depth()
Output: 2
```

**Example 2:**

```
Input:  g := NewGate(0, 5); g.High(), g.Low()
Output: 1, 1   // both clamped
```

**Example 3:**

```
Input:  g := NewGate(4, 2); g.Close(); g.Admit()
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.Cond with a state flag** | The predicate is the explicit `shut` flag, not a recomputed comparison. |
| 2 | **Hysteresis** | Two thresholds mean the reopen condition is not the inverse of the shut condition. |
| 3 | **Broadcast on reopen** | Reopening frees many slots at once, so every waiter's predicate becomes true together. |
| 4 | **`for` around Wait** | A woken producer re-checks `shut`; another producer may have refilled the gate first. |
| 5 | **Guarding the counter** | `Release` on an empty gate must be a no-op, never a negative depth. |

## Hint

Keep `shut` as a real field rather than testing `depth >= high` in the loop condition. That is what encodes the hysteresis: the flag is *set* at `high` and *cleared* at `low`, and those are two different numbers.

## Validate

```bash
make verify
go test -race ./...
```
