# The Workers That Never Hear The Bell

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Each request builds a small worker pool and stops it when the work is done. The goroutine count in the runtime metrics climbs all day and the goroutine dump is thousands of identical stacks parked on a channel receive. `Stop` sets a flag; nothing reads it, and a goroutine ranging over a channel only stops when the channel closes.

## Task

Fix the single planted bug in [workerleakbug.go](workerleakbug.go):

1. Find and fix the one bug so `Stop` actually shuts the workers down and returns.
2. Every submitted job must be processed before `Stop` returns its results.
3. Stopping a pool that never received a job must work too.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewPool(2, n*2); Submit(1); Stop()
Output: [2]
```

**Example 2:**

```
Input:  NewPool(4, n*n); Submit 1..20; Stop()
Output: 20 results
```

**Example 3:**

```
Input:  NewPool(3, f); Stop()
Output: [] — and it returns
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`for range ch` ends on close** | Nothing else stops it: not a flag, not a nil assignment, not the sender going away. |
| 2 | **The sender closes** | Closing from a worker would panic the others still sending or receiving on it. |
| 3 | **`wg.Wait` after the close** | Close is the signal, `Wait` is the join; both are needed and in that order. |

## Hint

The flag is set. What is the worker loop actually waiting on?

## Validate

```bash
make verify
```
