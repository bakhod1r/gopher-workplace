# The Missing 90%

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Slicing the profile by request kind shows reads at 10% and writes at 4%, and the two together account for a seventh of the CPU. The rest of the work did not vanish — it simply had no `kind` label, and the grouping threw it away.

## Task

Fix the single planted bug in [labelsumkeybug.go](labelsumkeybug.go):

1. Find and fix the one bug so samples lacking the label are grouped under `""` rather than dropped.
2. Samples with no labels at all belong in the same group.
3. The group totals must add up to the profile total; non-positive values must still be skipped.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  SumByLabel([{kind=read 3} {tenant=acme 4} {nil 1}], "kind")
Output: {read:3 "":5}
```

**Example 2:**

```
Input:  10 labelled and 90 unlabelled
Output: groups totalling 100
```

**Example 3:**

```
Input:  SumByLabel([{kind=read 0}], "kind")
Output: {} (non-nil)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unlabelled is a bucket** | Dropping it makes every share a fraction of a smaller, invisible denominator. |
| 2 | **Reading a nil map is safe** | `m[k]` yields the zero value; the comma-ok is not needed to avoid a panic. |
| 3 | **Check conservation** | Group totals should equal the profile total, and a test can say so. |

## Hint

`s.Labels[key]` already returns `""` for a missing key and for a nil map.

## Validate

```bash
make verify
```
