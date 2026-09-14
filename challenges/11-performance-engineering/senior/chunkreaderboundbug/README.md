# Reading Past The End Of The Data

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The chunker hands out views into the read buffer instead of copying, which is exactly right for throughput. It also hands out a final chunk that is a full `size` bytes long no matter how much data there actually was — because the read buffer is bigger than the read, and slicing does not stop at the length.

## Task

Fix the single planted bug in [chunkreaderboundbug.go](chunkreaderboundbug.go):

1. Find and fix the one bug so the final chunk stops at the end of the *data*, not the end of its backing array.
2. Chunks must still be views into `data`, not copies.
3. `CountBytes` must equal `len(data)` for every input.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  ChunkSizes("abcd", 2)
Output: [2 2]
```

**Example 2:**

```
Input:  ChunkSizes(backing[:5], 2)   // backing is 10 bytes
Output: [2 2 1]
```

**Example 3:**

```
Input:  CountBytes(backing[:37], 8)  // backing is 100 bytes
Output: 37
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`len` is the data, `cap` is the allocation** | Slicing up to `cap` is legal and silently exposes bytes nobody wrote. |
| 2 | **A read buffer is almost always longer than the read** | `buf[:n]` is the payload; `buf` is the arena. |
| 3 | **Views alias, so bounds are the only guard** | There is no copy step to catch the over-read. |

## Hint

Look at what the end of the final chunk is clamped against.

## Validate

```bash
make verify
```
