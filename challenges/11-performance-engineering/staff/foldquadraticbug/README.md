# Rendering The Report Costs More Than Collecting It

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A capture is aggregated in a second and then spends four minutes being turned into text. The profile of the profiler is almost entirely `runtime.concatstrings` and `memmove`: the report is rebuilt from scratch on every row, so writing the last line copies every line that came before it.

## Task

Fix the single planted bug in [foldquadraticbug.go](foldquadraticbug.go):

1. Find and fix the one bug so rendering is linear in the total output size.
2. 200,000 rows must render in well under three seconds, with no per-row reallocation.
3. The rendered text must not change: rows stay trimmed, and the trailing newline stays.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Render(["a;b 3"])
Output: "a;b 3\n"
```

**Example 2:**

```
Input:  Render(["a 1" "b 2"])
Output: "a 1\nb 2\n"
```

**Example 3:**

```
Input:  Render(200000 rows)
Output: 200000 lines, in well under a second
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strings are immutable** | `out += r` cannot extend anything; it allocates a new string and copies both sides. |
| 2 | **Σ i = n²/2** | Appending to a growing string `n` times copies the whole prefix each time. |
| 3 | **`strings.Builder`** | Writes into a growing buffer and hands it over without a final copy. |

## Hint

How many bytes does the last `+=` copy?

## Validate

```bash
make verify
```
