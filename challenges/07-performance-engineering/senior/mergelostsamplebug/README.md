# A Fleet Profile That Shows One Machine

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

Fifty pods' profiles are merged and the result looks exactly like one pod's — same magnitudes, same hot spots, none of the aggregate weight. The sample count says fifty profiles went in. The values say one came out.

## Task

Fix the single planted bug in [mergelostsamplebug.go](mergelostsamplebug.go):

1. Find and fix the one bug so values for the same function are summed across profiles.
2. The merged total must equal the sum of the inputs' totals.
3. No input profile may be modified, and merging nothing must still give an empty non-nil map.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Merge([{{a:1 b:5} 3} {{a:2 c:7} 4}])
Output: {{a:3 b:5 c:7} 7}
```

**Example 2:**

```
Input:  three profiles each with hot:100
Output: hot:300
```

**Example 3:**

```
Input:  Merge(nil)
Output: {{} 0}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Merging is addition** | Assignment keeps the last writer and silently discards everyone else. |
| 2 | **Conservation is the invariant** | Merged total equals the sum of the totals; test that, not the shape. |
| 3 | **The sample count still looks right** | Which is why the merge appears to have worked. |

## Hint

Compare what happens to `Samples` with what happens to each function's value.

## Validate

```bash
make verify
```
