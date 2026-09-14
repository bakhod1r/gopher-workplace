# Merging Ten Profiles Loses Nine

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Ten one-minute profiles are merged to get a picture of a full ten minutes. The merged report has roughly the sample count of a single minute, and the hot symbols look exactly like whichever run happened to be processed last. Work done in the earlier runs is not showing up anywhere.

## Task

Fix the single planted bug in [mergelostsamplebug.go](mergelostsamplebug.go):

1. Find and fix the one bug so a symbol appearing in several profiles carries the sum of its values.
2. Repeats within a single profile must sum too.
3. Symbols seen once keep their own value, and the output ordering must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Merge([[{a 1}] [{a 2}]])
Output: [{a 3}]
```

**Example 2:**

```
Input:  Merge([[{a 1} {a 4}]])
Output: [{a 5}]
```

**Example 3:**

```
Input:  Merge([[{a 1} {b 2}] [{b 3}]])
Output: [{b 5} {a 1}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Accumulate vs assign** | `m[k] = v` replaces; `m[k] += v` accumulates. One character separates them. |
| 2 | **Last-write-wins is silent** | No error, no panic — just a total that is quietly too small. |
| 3 | **Sanity-check the merge** | The merged total must equal the sum of the inputs' totals; assert it. |

## Hint

Ask what happens to the value already stored under that symbol.

## Validate

```bash
make verify
```
