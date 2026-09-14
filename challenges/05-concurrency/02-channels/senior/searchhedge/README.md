# Hedged Shard Search

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

Search fans a query out to every shard and answers as soon as enough hits are in. The shards that lose the race are supposed to be cancelled straight away: each query is handed a `done` channel, and closing it releases the shard connection and retires the goroutine.

In production the process slowly accumulates goroutines and shard connections, one set per search.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [searchhedge.go](searchhedge.go) so that:

1. The first `want` hits are returned.
2. Every shard that did not win is cancelled before the function returns.
3. No goroutine is left blocked after the search completes.
4. An empty shard list, or a `want` of zero or less, returns `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  shards a,b,c want 1
Output: the first hit; b and c are cancelled
```

**Example 2:**

```
Input:  shards a want 5
Output: the single hit from a
```

**Example 3:**

```
Input:  no shards, want 2
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Close as a broadcast | One `close(done)` cancels every waiting goroutine at once — no per-goroutine bookkeeping. |
| 2 | Early return, live producers | Returning does not stop the goroutines you started; whatever they are blocked on stays blocked. |
| 3 | The `select` escape arm | The `case <-done` in each goroutine only helps if somebody actually closes `done`. |
| 4 | Leak, not deadlock | The caller gets its answer, so nothing looks broken — the cost shows up as goroutine and connection growth. |

## Hint

Every goroutine has a cancellation arm. Search the function for the line that is supposed to arm it.

## Validate

```bash
make verify
```
