# The Last Few Bytes Of Every Upload Are Missing

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Payloads are chunked for a batched write. Files whose length is an exact multiple of the chunk size arrive intact; every other file is truncated by up to one chunk. Nobody noticed during testing because the fixtures were all round numbers.

## Task

Fix the single planted bug in [chunkreaderboundbug.go](chunkreaderboundbug.go):

1. Find and fix the one bug so a final partial chunk is emitted.
2. Exact multiples must produce exactly the same chunks as before, with no trailing empty chunk.
3. Chunks stay views into `data`, not copies, and `size <= 0` still yields nothing.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Chunks("abcde", 2)
Output: ["ab" "cd" "e"]
```

**Example 2:**

```
Input:  Chunks("abcd", 2)
Output: ["ab" "cd"]
```

**Example 3:**

```
Input:  Chunks("ab", 10)
Output: ["ab"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Loop bound vs slice bound** | The loop should run while `i < len(data)`; it is the *end index* that needs clamping. |
| 2 | **`min` for the tail** | `end := min(i+size, len(data))` handles the remainder and the oversized-size case at once. |
| 3 | **The completeness invariant** | Concatenating the chunks must reproduce the input; assert that rather than the chunk list. |

## Hint

Ask what the loop condition does when fewer than `size` bytes remain.

## Validate

```bash
make verify
```
