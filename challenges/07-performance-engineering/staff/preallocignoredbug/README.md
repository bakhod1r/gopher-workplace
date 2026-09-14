# The Prealloc That Became A Prefix

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The metrics scaler preallocates its result because the output size is known
from the input size — a single allocation per batch instead of a growth
staircase. The sums it feeds into the rollup are right. The dashboards that
join scaled values back to their sample names by position are showing zeros
for every series.

## Task

Fix the single planted bug in [preallocignoredbug.go](preallocignoredbug.go):

1. Make `Scale` return exactly one value per input sample.
2. The scaled values must be at the positions their samples occupy.
3. Scaling a batch of 100000 samples must cost a single allocation.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Scale([]Sample{{"a", 1}, {"b", 2}}, 10)
Output: [10 20]
```

**Example 2:**

```
Input:  len(Scale(make([]Sample, 100000), 1))
Output: 100000
```

**Example 3:**

```
Input:  Label([]Sample{{"a", 1}, {"b", 2}}, 10)
Output: map[a:10 b:20]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`make([]T, n)` versus `make([]T, 0, n)`** | The first argument after the type is length; capacity is the third. |
| 2 | **`append` writes past the length** | It never fills the zero values a length argument created; it appends after them. |
| 3 | **An alloc ceiling is the proof** | Overshooting the prealloc forces a growth reallocation, which `AllocsPerRun` counts. |

## Hint

Count the arguments to `make` and ask which one the loop is relying on.

## Validate

```bash
make verify
```
