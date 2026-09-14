# Latency Window

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Every request records its latency into a fixed-size window; the p99 estimator reads the window from its own goroutine every few seconds. Writes take the window's mutex. The read path was left lock-free because it already copies the samples out — "a copy cannot be corrupted".

`-race` disagrees, and the estimator occasionally reads a sample slot that holds nothing yet.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [metricswindow.go](metricswindow.go) so that:

1. `Recent` returns the samples in the window, oldest first, as a copy.
2. Mutating the returned slice never affects the window.
3. Reads are consistent snapshots: no sample from a half-finished eviction.
4. 100_000 records across every core with a concurrent estimator are race-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  size 3; Record(1), Record(2)
Output: [1 2]
```

**Example 2:**

```
Input:  size 2; Record(1), Record(2), Record(3)
Output: [2 3]
```

**Example 3:**

```
Input:  size 3, nothing recorded
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Copying is not synchronising | `copy` reads the source; reading concurrently with a writer is a race whatever you do with the bytes afterwards. |
| 2 | The slice header is shared state too | `len`, `cap` and the data pointer are three words the writer updates; a reader can see them mid-update. |
| 3 | Eviction shifts the array | The `copy(w.samples, w.samples[1:])` window shift means a racing reader can observe duplicated or missing samples. |
| 4 | Lock scope = invariant scope | The lock must cover reading `len(w.samples)` *and* the copy, since that pair is the snapshot. |

## Hint

`Record` takes `w.mu`. List every other function that touches `w.samples`.

## Validate

```bash
make verify
```
