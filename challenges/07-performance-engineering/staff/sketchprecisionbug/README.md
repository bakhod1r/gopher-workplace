# The Sketch With Constant-Width Buckets

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

Latency is summarised with a sketch that promises one percent relative error
over everything from sub-millisecond cache hits to multi-minute batch jobs. The
p99 of the slow endpoints matches the raw data closely. The fast endpoints
report latencies an order of magnitude above what the traces show, and the
sketch is using far more memory per series than its sizing note predicted.

## Task

Fix the single planted bug in [sketchprecisionbug.go](sketchprecisionbug.go):

1. Make each bucket's width grow in proportion to where it sits.
2. The relative error must stay within `alpha` at every magnitude in range.
3. Covering the range must need a number of buckets proportional to its log.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(0.01).RelativeError(500)
Output: at most 0.01
```

**Example 2:**

```
Input:  New(0.01).RelativeError(0.005)
Output: at most 0.01
```

**Example 3:**

```
Input:  New(0.01).Buckets()
Output: under 1000 (six orders of magnitude)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Relative versus absolute error** | A fixed bucket width is a shrinking relative error at the top and an exploding one at the bottom. |
| 2 | **Geometric bucket boundaries** | Multiplying by `gamma = (1+a)/(1-a)` makes the midpoint of every bucket within `a` of anything in it. |
| 3 | **Bucket count follows the log of the range** | Geometric boundaries cover 10^6 in hundreds of buckets; constant ones need tens of thousands. |

## Hint

Compare how the boundary advances with how the value it is bounding grows.

## Validate

```bash
make verify
```
