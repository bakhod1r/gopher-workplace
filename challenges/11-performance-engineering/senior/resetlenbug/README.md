# The Reused Log Buffer Keeps Growing

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A hot logging path reuses one byte buffer to avoid allocating per line. After a few thousand requests the "line" it emits is a few thousand lines long, memory climbs steadily, and the writes get slower the longer the process runs. The buffer is being reused, but nothing is actually being cleared.

## Task

Fix the single planted bug in [resetlenbug.go](resetlenbug.go):

1. Find and fix the one bug so each call renders exactly one line.
2. The buffer's existing capacity must still be reused — no reallocation on the second call.
3. Do not change the function signature.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  AppendLine(nil, "GET", 200)
Output: "GET 200\n"
```

**Example 2:**

```
Input:  AppendLine(AppendLine(nil,"GET",200), "POST", 404)
Output: "POST 404\n"
```

**Example 3:**

```
Input:  AppendLine(nil, "X", -1)
Output: "X -1\n"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Length vs capacity** | `b[:0]` keeps the array and drops the contents; `b[:len(b)]` is a no-op. |
| 2 | **Reuse means reset** | Carrying a buffer across calls is only a win if each call starts from zero length. |
| 3 | **Unbounded growth** | An append-only buffer reallocates ever larger backing arrays — the opposite of the intended optimisation. |

## Hint

Work out what `buf[:len(buf)]` changes. Nothing.

## Validate

```bash
make verify
```
