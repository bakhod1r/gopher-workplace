# Metric Window Roll-Up

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

The metrics agent folds raw counter samples into fixed windows and hands one sum per window to the remote-write loop, which ranges over the writer channel. When the series ends, the writer is closed so that loop can retire.

The agent crashes at the end of every series.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [metricsrollup.go](metricsrollup.go) so that:

1. One sum is written per full window, in order.
2. A trailing partial window is written too.
3. The writer channel is closed exactly once.
4. `RollUp` never panics, including on an empty sample set.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  samples 1,2,3,4 window 2
Output: 3, 7, then closed
```

**Example 2:**

```
Input:  samples 1,2,3 window 2
Output: 3, 3, then closed
```

**Example 3:**

```
Input:  no samples, window 2
Output: closed with nothing written
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `defer close` is already a close | A deferred close runs on every exit path — adding another at the end of the body guarantees two. |
| 2 | Close of a closed channel panics | There is no idempotent close in Go; "just in case" closes are always bugs. |
| 3 | Pick one close site | Either the `defer` at the top or an explicit call at the bottom — never both. |
| 4 | Panics on the producer side | The consumer sees a truncated series and no error; the producer's stack is where the truth is. |

## Hint

Read the first line of the function, then the last one.

## Validate

```bash
make verify
```
