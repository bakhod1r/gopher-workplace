# The Reset That Frees The Buffer

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The stream encoder was written to allocate once and reuse its buffer for every record. It produces correct output, and the allocation profile shows one allocation per record anyway. `Reset` is doing more than resetting.

## Task

Fix the single planted bug in [resetlenbug.go](resetlenbug.go):

1. Find and fix the one bug so `Reset` keeps the buffer's capacity.
2. `Reset` must still leave the record empty and correct for the next append.
3. Encoding a warm stream must run with zero allocations per record.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  e.AppendInt(42); e.Reset(); e.Len()
Output: 0
```

**Example 2:**

```
Input:  e.AppendInt(42); e.Reset(); e.Cap()
Output: 256 (the buffer NewEncoder allocated)
```

**Example 3:**

```
Input:  AllocsPerRun over Reset + 10 appends on a warm encoder
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`s = s[:0]` versus `s = nil`** | Both give length 0; only the first keeps the backing array. |
| 2 | **Reuse means the capacity survives** | The whole point is that the next record's appends find room already there. |
| 3 | **`testing.AllocsPerRun` proves it** | The behaviour is a count, not a feeling; assert the ceiling. |

## Hint

Both forms make `Len` zero. Only one makes `Cap` non-zero.

## Validate

```bash
make verify
```
