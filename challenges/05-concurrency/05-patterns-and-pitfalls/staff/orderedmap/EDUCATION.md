# Ordered Map

## Intuition

A fan-out into a single shared channel emits in *completion* order. That is fine when the consumer can sort, and fatal when it writes each item straight to its final position — which is exactly what a PDF writer does.

The fix is to separate the two concerns. Give every page a one-place channel of its own, so a renderer can deposit its result and move on without waiting for anybody. Then a single emitter walks the slots *in index order*, receiving from each in turn: page 3 is emitted when page 3 is ready, never before, and never after page 4.

Concurrency does not disappear — it is bounded explicitly by a semaphore of `workers`, which is what the parameter meant all along. What ordering costs is buffering: a slow early page delays emission while later pages sit finished in their slots. That is inherent to the contract, and it is bounded by the document, not by chance.

## Approach

1. Allocate one buffered (capacity 1) channel per page.
2. Render concurrently under a `workers` semaphore, each goroutine writing to its own slot.
3. Emit by receiving from the slots in index order, then close the stream.

## Solution

```go
// One slot per page, rendered concurrently and handed over in page order.
slots := make([]chan string, len(pages))
for i := range slots {
	slots[i] = make(chan string, 1)
}

sem := make(chan struct{}, workers)
var wg sync.WaitGroup
for i, page := range pages {
	sem <- struct{}{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { <-sem }()
		slots[i] <- render(page)
	}()
}

go func() {
	defer close(out)
	for _, slot := range slots {
		out <- <-slot
	}
	wg.Wait()
}()
```

## Walkthrough

- Even the 50-page case fails with the bug: with four workers on a shared channel, completion order diverges from page order immediately.
- `TestUnevenRenderTimesKeepOrder` makes it systematic — the first 16 pages are deliberately slow, so a completion-ordered stream starts at page 16.
- `TestRenderingIsConcurrent` guards the obvious wrong fix: rendering serially would be perfectly ordered, so the test requires a peak concurrency above one and at most `workers`.
- `TestLongDocumentLeavesNothingRunning` checks 20_000 pages end to end and settles the goroutine count.
- The capacity-1 slots are what keep renderers from blocking on a consumer that has not reached their page yet.

## Pitfalls

- Fan-in through one shared channel when order matters — the defect here.
- Buffering the output channel: buffering changes nothing about which sender wins the race.
- Sorting afterwards: impossible for a stream, and it would require holding the whole document.
- Unbuffered slots: each renderer then blocks until the emitter reaches its page, which serialises the rendering.
