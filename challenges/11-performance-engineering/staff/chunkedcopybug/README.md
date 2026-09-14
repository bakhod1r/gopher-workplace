# The Chunked Copy That Restarts Every Chunk

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The transfer stage moves payloads into a destination buffer in fixed-size chunks and accounts for every byte it touches, so the cost of a transfer can be compared against the size of the payload. Small payloads that fit in one chunk come through intact. Large ones arrive corrupted, and the byte counter reports fifty times more work than there are bytes.

## Task

Fix the single planted bug in [chunkedcopybug.go](chunkedcopybug.go):

1. Make each chunk copy its own window of the source into the matching window of the destination.
2. The destination must equal the source for any payload and any chunk size.
3. Total bytes copied must equal the payload size, not grow with the square of it.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Copy(dst[8], []byte("abcdefgh"), 2); string(dst)
Output: "abcdefgh"
```

**Example 2:**

```
Input:  c.Copy(dst[100000], src[100000], 512); c.Copied()
Output: 100000
```

**Example 3:**

```
Input:  c.Copy(dst[100000], src[100000], 512); c.Chunks()
Output: 196
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Windowed loops** | Both sides of a chunk copy advance; a fixed start on one side makes the loop quadratic. |
| 2 | **`copy` returns the minimum length** | The count is capped by the shorter side, which hides the mistake behind a plausible return value. |
| 3 | **Counting work, not timing it** | An instrumented byte counter turns "is this O(n) or O(n^2)?" into an assertion. |

## Hint

Compare the two slice expressions passed to `copy`: one of them does not move with the loop.

## Validate

```bash
make verify
```
