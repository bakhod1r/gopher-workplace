# CDN Cache Warmer

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

After a deploy, the edge cache is cold and the first real users pay for every origin fetch. The warm-up job pre-renders the hot key list — which arrives with plenty of duplicates, because it is stitched together from several traffic reports. Warming the same key twice costs a full origin round trip, so a dedupe stage sits between the request stream and the warmer pool.

## Task

Implement the stubbed function in [cachewarmer.go](cachewarmer.go) so that:

1. Stage 1 emits the requested keys; stage 2 drops keys already seen and counts them; stage 3 is a pool of `workers` warmers (a count below 1 means 1).
2. Return the warmed entries sorted, and the number of dropped duplicates.
3. Never call `warm` twice for the same key.
4. Closing `done` stops all three stages with no goroutine left blocked.
5. Return an empty (non-nil) slice and zero duplicates when there is nothing to warm.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  WarmCache(open done, ["a" "b" "a"], 2, warm)
Output: {Warmed:["hot:a" "hot:b"] Duplicates:1}
```

**Example 2:**

```
Input:  WarmCache(open done, ["a" "a" "a" "a"], 2, warm)
Output: {Warmed:["hot:a"] Duplicates:3}
```

**Example 3:**

```
Input:  WarmCache(closed done, ["a" "b"], 2, warm)
Output: {Warmed:[] Duplicates:0}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Stage-owned state | The `seen` map lives in one goroutine, so it needs no mutex — confinement beats locking. |
| 2 | Pipeline into a pool | A single-goroutine stage can feed a many-goroutine stage; the channel between them is the seam. |
| 3 | Counting in the right place | Duplicates are counted by the stage that detects them, and read only after it has finished. |
| 4 | or-done through every stage | Each send pairs with `case <-done:` so a cancelled warm-up unwinds all three stages. |

## Hint

Order matters: the dedupe stage must finish before you read its counter. Wait for it and for the warmer pool before building the report.

## Validate

```bash
make verify
```
