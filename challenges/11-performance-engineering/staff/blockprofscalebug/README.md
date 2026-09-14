# The Block Profile Reports More Cycles Than The Machine Has

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A block profile taken at a rate of one in a hundred says a single channel send spent seven million cycles blocked, on a run that lasted a fraction of that. The blocked nanoseconds from the same records look plausible, and at a rate of one the whole report is exact — which is why nobody suspected the scaling step until someone raised the rate and watched one column grow with the square of it.

## Task

Fix the single planted bug in [blockprofscalebug.go](blockprofscalebug.go):

1. Find and fix the one bug so every sampled quantity is scaled by the rate exactly once.
2. `Scale` must keep returning a new slice and leave its input untouched.
3. The guard must not change: a rate below one is treated as one.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Scale([{a 2 500 700}], 100)
Output: [{a 200 50000 70000}]
```

**Example 2:**

```
Input:  Scale([{a 3 9 27}], 1)
Output: [{a 3 9 27}]
```

**Example 3:**

```
Input:  Scale([{a 1 40 40}], 50)
Output: [{a 50 2000 2000}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sampling rates** | One event in `rate` is recorded, so each record stands for `rate` events — one factor, not two. |
| 2 | **Extrapolation is linear** | Every sampled quantity in a record carries the same weight; scaling them differently breaks their ratio. |
| 3 | **Identity at rate one** | A rate of one hides every scaling error, so it can never be the only case you test. |

## Hint

Compare the three assignments to each other, not to what each one looks like alone.

## Validate

```bash
make verify
```
