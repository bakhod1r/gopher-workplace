# Crawl Pool

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The crawler takes a `workers` setting so operators can be polite to the sites they fetch and keep the box alive. It is passed in, it is documented, and on the 200-URL test frontier everything behaves. Against a real 20,000-URL frontier the process opens twenty thousand connections at once, the goroutine count explodes, and the remote site starts returning 429s.

The code in [crawlpool.go](crawlpool.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `CrawlAll` so that:

1. At most `workers` fetches are in flight at any instant, for a frontier of any size.
2. The crawler's goroutine count stays bounded by the pool, not by the frontier — the graded constraint, asserted from inside the fetcher with `runtime.NumGoroutine`.
3. The byte total is unchanged, and every URL is fetched exactly once.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
CrawlAll([]string{"a", "bb"}, 2, size) => 3
```

**Example 2:**

```
CrawlAll(nil, 4, size)                 => 0
```

**Example 3:**

```
CrawlAll([]string{"a"}, 0, size)       => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Goroutine-per-item blowup** | A goroutine is cheap, not free: a stack that starts at 8 KB and grows, plus a scheduler entry, times the size of the input. |
| 2 | **Worker pool over a queue channel** | Start `workers` goroutines that `range` over a channel; the channel is the backlog, and its consumers are the limit. |
| 3 | **`close` as the end-of-work signal** | Closing the queue ends every worker's `range` loop exactly once, so `Wait` returns when the last item is done. |
| 4 | **Bounded concurrency vs bounded goroutines** | A semaphore bounds *in-flight work* while still allocating a goroutine per item; a pool bounds both. |

## Hint

Which number in this function decides how many goroutines exist — `workers`, or `len(urls)`?

## Validate

```bash
make verify
go test -race ./...
```
