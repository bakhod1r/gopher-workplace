# Crawler Cancellation

## Intuition

Checking a cancellation channel at the top of a loop feels like diligence, and it answers the wrong question. It tells you whether the crawl was cancelled *at that instant* — but the goroutine then walks into a blocking send, and a goroutine parked in `out <- p` is not running any code at all. It cannot re-check `done`. It cannot time out. Nothing short of a receiver taking the value will ever move it again, and the whole premise of cancellation is that the receiver has gone away.

The rule this teaches generalises to every blocking operation in Go: **cancellation has to be a case in the same `select` as the operation you might block on.** Not before it, not after it. If the send can park, the send itself must be interruptible.

Note also how the buffer changes the symptom without changing the bug. Unbuffered, the crawler parks on the very next page. With a 256-slot buffer it happily fetches 256 more pages first and then parks. The leak is identical; only the timing and the wasted work differ, which is exactly why this survives review and light testing.

## Approach

1. Keep the top-of-loop `select` with `default` — it is a useful cheap check that avoids a wasted `fetch` when cancellation has already happened.
2. Make the send itself a `select` with two cases: `out <- p` and `<-done`.
3. On `<-done`, `return` — the deferred `close(out)` still runs, so a consumer that is still ranging sees the stream end cleanly.

## Solution

```go
// Package crawlercancel — Gopher Workplace challenge.
package crawlercancel

// Page is one fetched crawl result.
type Page struct {
	URL   string
	Bytes int
}

// Crawl fetches every URL and streams the results to out, stopping early when
// done is closed. A cancelled crawl must unwind immediately: the consumer stops
// receiving the moment it cancels, so no goroutine may be left holding a value
// nobody will ever take.
//
// Examples:
//
//	Crawl(urls, fetch, done, out) => out receives one Page per URL, then closes
//	close(done) mid-crawl         => Crawl returns and closes out promptly
func Crawl(urls []string, fetch func(string) Page, done <-chan struct{}, out chan<- Page) {
	defer close(out)

	for _, u := range urls {
		select {
		case <-done:
			return
		default:
		}

		p := fetch(u)

		select {
		case out <- p:
		case <-done:
			return
		}
	}
}
```

## Walkthrough

- `TestCancelStopsTheCrawl` is the decisive test, and the important detail is that the consumer **stops receiving** after cancelling. It takes five pages, closes `done`, and never touches `out` again. The planted crawler is by then parked in `out <- p` for page six; the close of `done` is invisible to it, and `waitGoroutines` reports the leak after a bounded wait rather than hanging.
- The `cancel_immediately` row cancels before taking anything, so the crawler is parked on its very first send. The `cancel_large_buffer` row shows the buffer only defers the problem: the crawler fills 256 slots, then parks anyway.
- `TestCancelledCrawlStillClosesOut` covers the other half of the contract with a consumer that keeps ranging: cancelling mid-stream must still end the stream — fewer pages than the full run, but a proper close, so `for range out` terminates.
- `TestRepeatedCancellationsDoNotLeak` is the resource ceiling. Five hundred abandoned crawls, checking `runtime.NumGoroutine()` every round so the leak is reported at the round it appears. Under the planted code the count grows by one per round and trips within a handful of iterations.

## Pitfalls

- **Checking `done` only at the top of the loop.** The planted defect: correct at the instant it is evaluated, useless one line later.
- **Adding a second check *after* the send.** The goroutine never reaches it — it is parked in the send.
- **Making `out` "big enough".** A buffer bounds how many pages are wasted before the park, not whether it happens.
- **`select { case out <- p: default: }` to avoid blocking.** That turns a leak into silent page loss for a consumer that is merely slow rather than gone.
- **Forgetting `defer close(out)`** on the cancelled path. A ranging consumer then blocks forever — the leak moves from the producer to the consumer.
- **Closing `done` inside `Crawl`.** `done` belongs to the caller; the producer may only receive from it.
- **Spawning a goroutine per send to "avoid blocking".** Every abandoned send becomes an abandoned goroutine, and the ceiling test catches it immediately.
