# Adding Milliseconds To Microseconds

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Two services report latency histograms with the same number of buckets — one in milliseconds, one in microseconds — and the fleet-wide merge accepts them happily. The result is a histogram of nothing: counts under `[0,1ms)` added to counts under `[0,1µs)`.

## Task

Fix the single planted bug in [histmergewidthbug.go](histmergewidthbug.go):

1. Find and fix the one bug so histograms whose bucket *edges* differ are rejected, not just those with a different bucket count.
2. Matching histograms must still merge by summing counts.
3. The malformed-input check and the no-aliasing guarantee must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Merge({[1 5] ...}, {[1 5] ...})
Output: summed counts, true
```

**Example 2:**

```
Input:  Merge({[1 5] ...}, {[1 6] ...})
Output: false
```

**Example 3:**

```
Input:  Merge({[1 10 100] ...}, {[1000 10000 100000] ...})
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Same length is not same partition** | Bucket counts only add when the edges are identical. |
| 2 | **`slices.Equal` compares contents** | Comparing slices with `==` does not compile; comparing lengths is not enough. |
| 3 | **Wrong merges look right** | The output has the right shape, the right totals, and no meaning at all. |

## Hint

The check between the markers compares how many bounds there are, not what they are.

## Validate

```bash
make verify
```
