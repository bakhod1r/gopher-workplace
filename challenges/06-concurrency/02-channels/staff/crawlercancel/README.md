# Crawler Cancellation

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The crawler streams fetched pages to a consumer and takes a `done` channel so the consumer can stop it early — a user closes the tab, a budget is exhausted, a deadline passes. Cancellation happens constantly, and a crawler that does not actually stop is a goroutine that lives until the process dies, holding its fetch buffers with it.

The code checks `done` at the top of every iteration, which is the obvious place and reads as thorough. Under any test where the consumer keeps draining, it passes. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Crawl` so that:

1. An uncancelled crawl streams one `Page` per URL and closes `out`.
2. A crawl cancelled **while the consumer has stopped receiving** unwinds immediately — no goroutine is left parked on a send.
3. `out` is always closed, cancelled or not.
4. Five hundred abandoned crawls leave the goroutine count at its baseline (`runtime.NumGoroutine()`).
5. It holds for an unbuffered `out` and for a large buffered one alike.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Crawl(urls, fetch, done, out) => one Page per URL, then out closes
```

**Example 2:**

```
consumer takes 5 pages, closes done, stops receiving => Crawl returns promptly
```

**Example 3:**

```
close(done) before any page is taken => Crawl returns having sent nothing
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A blocked send ignores everything** | Once parked in `out <- p`, a goroutine cannot observe `done`, a flag, or anything else. |
| 2 | **Cancellation must be *in* the blocking operation** | `select` with the send and `<-done` as sibling cases is the only way to be interruptible while sending. |
| 3 | **Polling before the block is not enough** | The check passes, then the send blocks forever; the window is the whole rest of the program's life. |
| 4 | **Buffers only delay it** | A buffered `out` postpones the parked send until the buffer fills — same leak, later. |
| 5 | **`defer close(out)`** | Every return path, including the cancelled one, must still close the channel. |

## Hint

Trace a crawler that has just passed the `done` check and is now sending a page to a consumer that has already walked away. Ask what, if anything, can wake it.

## Validate

```bash
make verify
go test -race ./...
```
