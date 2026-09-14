# Social Timeline Fan-In

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The timeline service polls several social sources — each with its own connection, its own rate limit, and its own latency — and has to present them as one merged stream. Fan-in is the pattern: one producer goroutine per source, one merged channel, one collector. When the user navigates away the whole merge must stop at once, which is what the `done` channel is for.

## Task

Implement the stubbed function in [feedmergestream.go](feedmergestream.go) so that:

1. Give every source its own goroutine writing `render(source, post)` values into one shared merged channel.
2. Close the merged channel exactly once, after all producers have finished.
3. Collect the merged values and return them **sorted**.
4. Closing `done` stops every producer and the collector, leaving no goroutine blocked on a send.
5. Return an empty (non-nil) slice when there is nothing to merge.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  MergeFeeds(open done, {"tw": ["a"], "fb": ["b"]}, render)
Output: ["fb/b" "tw/a"]
```

**Example 2:**

```
Input:  MergeFeeds(open done, nil, render)
Output: []
```

**Example 3:**

```
Input:  MergeFeeds(closed done, {"tw": ["a"]}, render)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Fan-in | N producers, one channel; the merge is free, the *termination* is the design problem. |
| 2 | The closer goroutine | `go func(){ wg.Wait(); close(merged) }()` is the only safe way to close a multi-writer channel. |
| 3 | Collect while producing | The caller must range the merged channel concurrently, or the unbuffered sends deadlock. |
| 4 | Map iteration order | Ranging a map is deliberately randomised, so the merged output must be sorted before comparison. |

## Hint

`wg.Add(1)` for each source *before* launching it, then a single closer goroutine does `wg.Wait(); close(merged)`. Never call `close` from a producer.

## Validate

```bash
make verify
```
