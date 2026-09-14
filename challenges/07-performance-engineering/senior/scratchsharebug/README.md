# Every Row Is The Last Row

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

Batch formatting reuses one scratch buffer so the hot loop allocates once instead of once per row. The CSV it produces has the right number of columns and the wrong values: every column holds the last integer in the batch. `Format` on its own is fine, which is why this survived review.

## Task

Fix the single planted bug in [scratchsharebug.go](scratchsharebug.go):

1. Find and fix the one bug so each entry returned by `FormatAll` holds its own value.
2. The scratch buffer must still be reused across iterations — it is the optimisation.
3. `JoinAll` must follow, including across values of different widths.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  FormatAll([1 2 3])
Output: ["1" "2" "3"]
```

**Example 2:**

```
Input:  FormatAll([100 7])
Output: ["100" "7"]
```

**Example 3:**

```
Input:  JoinAll([1 2 3], ',')
Output: "1,2,3"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A shared scratch buffer must not escape** | The moment a slice over it is stored, every stored slice is the same memory. |
| 2 | **The last write wins** | All entries read back as the final value, so the bug looks like "the loop only ran once". |
| 3 | **Different widths expose it** | `["100" "7"]` becomes `["7" "7"]` or `["7" "7"]` with stale length, depending on the reslice. |

## Hint

All three entries in the result are the same slice header.

## Validate

```bash
make verify
```
