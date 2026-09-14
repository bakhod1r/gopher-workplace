# The Last Few Bytes Of Every Capture Arrive As Zeroes

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Captures that happen to be a whole number of chunks long decode perfectly. Every other capture loses its tail: the last record is truncated mid-field, and the decoder blames the producer. The size of the loss is always smaller than the chunk size, which is why it went unnoticed for as long as the chunk was 64 KiB and the profiles were megabytes.

## Task

Fix the single planted bug in [chunkedcopybug.go](chunkedcopybug.go):

1. Find and fix the one bug so the final short chunk is copied too.
2. The copy must stay chunked and linear — one destination block, no per-chunk allocation.
3. No write may go past the end of either buffer, and a chunk size below one must still be treated as one.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Drain("abcdef", 2)
Output: "abcdef"
```

**Example 2:**

```
Input:  Drain("abcde", 2)
Output: "abcde"
```

**Example 3:**

```
Input:  Drain("abc", 64)
Output: "abc"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Loop bounds on chunks** | `off+chunk <= len` stops before the remainder; `off < len` walks every chunk including the short one. |
| 2 | **Clamping the end** | With the loop bound fixed, the slice end must be clamped or the last chunk slices out of range. |
| 3 | **Chunk-sized blind spots** | A fault smaller than one chunk hides behind any input that divides evenly. |

## Hint

Which inputs make the loop condition and `len(src)` disagree?

## Validate

```bash
make verify
```
