# The Arena That Resets Its Chunks Away

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The request pipeline carves its per-request scratch memory out of a bump allocator and calls `Reset` at the end of every request. The whole point is that the chunks survive the reset, so a steady-state server stops asking the runtime for memory entirely. In production the arena's chunk allocation rate tracks the request rate exactly.

## Task

Fix the single planted bug in [arenareusebug.go](arenareusebug.go):

1. Make `Reset` rewind the allocator to the start of its existing chunks.
2. `Reset` must keep every chunk the arena has already grown, so `Chunks` and `Bytes` are unchanged by it.
3. A repeated round of identical allocations must stop allocating once the arena reaches its steady state.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a := NewArena(256); a.Alloc(256); a.Alloc(256); a.Reset(); a.Chunks()
Output: 2
```

**Example 2:**

```
Input:  a := NewArena(4096); a.Round(64, 128) repeated 100000 times; a.ChunksAllocated()
Output: 2 (whatever the first round needed, and no more)
```

**Example 3:**

```
Input:  AllocsPerRun over a.Round(64, 128) on a warm arena
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Bump allocation** | A reset is a cursor moving back to zero, not memory being handed back. |
| 2 | **`s = s[:0]` still drops the elements** | Truncating a slice of slices releases every chunk it referenced. |
| 3 | **Steady state** | Reuse is proved by a counter that stops growing, not by the first round being fast. |

## Hint

`Reset` sets three fields; only two of them are part of rewinding.

## Validate

```bash
make verify
```
