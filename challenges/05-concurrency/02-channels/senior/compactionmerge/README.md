# LSM Segment Compaction

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Compacting an LSM level rewrites each segment and streams the results back over an unbuffered channel — deliberately unbuffered, so a slow writer pushes back on the compactor instead of letting a whole level pile up in memory. The caller collects the merged names once the compactor is under way.

Compaction never completes on any level that has segments in it.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [compactionmerge.go](compactionmerge.go) so that:

1. Every segment is compacted exactly once, and the names come back in order.
2. `MergeSegments` always returns.
3. The merge channel stays unbuffered — do not turn it into a queue.
4. An empty level returns `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  segments s1,s2, compact = ToUpper
Output: [S1 S2]
```

**Example 2:**

```
Input:  segments s1
Output: [S1]
```

**Example 3:**

```
Input:  no segments
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Waiting before draining deadlocks | The compactor cannot finish until its sends are received, and the receiver has not started. |
| 2 | Completion vs. delivery | `finished` says the producer is done; the values themselves still have to be taken off the channel. |
| 3 | Where the wait belongs | After the drain loop, where it is a no-op — or dropped entirely, since the channel close already carries the news. |
| 4 | Empty input hides it | With no segments the goroutine finishes immediately, so the bug only appears with real work. |

## Hint

Trace a level with one segment: the compactor is parked on its send. What is the caller doing at that moment?

## Validate

```bash
make verify
```

## Validate

```bash
make verify
```
