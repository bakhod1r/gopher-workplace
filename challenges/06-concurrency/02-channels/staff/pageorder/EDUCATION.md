# Ordered Page Renderer

## Intuition

A channel gives you a strong ordering guarantee and a narrower one than people assume: values sent **by one goroutine** are received in the order that goroutine sent them. With eight workers sending into the same channel there is no global order to guarantee — arrival order is simply the order in which the scheduler let them complete their sends.

So a worker pool that sends results directly downstream is, by construction, an unordered pipeline. Nothing is racing in the data-race sense; `-race` is silent, every page is rendered exactly once, and the output is still garbage because it is in the wrong sequence.

The fix is to separate **completion** from **delivery**. Let the workers finish in any order and deposit their results where they belong — `rendered[i]`, addressed by index. Distinct elements of a slice are distinct memory, so concurrent writes to different indices need no synchronisation at all. Then emit sequentially, from one goroutine, which is exactly the situation in which a channel's ordering guarantee applies.

## Approach

1. Allocate `rendered := make([]Page, len(pages))` for the results.
2. Keep the pool exactly as it is, but have each worker store into `rendered[i]` instead of sending.
3. Dispatch the indices, `close(jobs)`, and `wg.Wait()` — after which every element is written and safely published to this goroutine by the `WaitGroup`.
4. Emit `rendered` in order to `out`, then let the existing `close(out)` run.

## Solution

```go
// Package pageorder — Gopher Workplace challenge.
package pageorder

import "sync"

// Page is one rendered page of a paginated report.
type Page struct {
	Index int
	Body  string
}

// Render renders every page concurrently across a fixed pool of workers and
// emits them to out in *input order*. The consumer streams the pages straight
// into a PDF, so page 7 must arrive after page 6 — rendering may happen in any
// order, but delivery may not.
//
// Examples:
//
//	Render(pages, render, out, 4) => pages 0,1,2,… in order, then out closes
//	Render(nil, render, out, 4)   => out is closed with nothing sent
func Render(pages []string, render func(string) Page, out chan<- Page, workers int) {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan int)
	var wg sync.WaitGroup

	rendered := make([]Page, len(pages))

	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				p := render(pages[i])
				p.Index = i
				rendered[i] = p
			}
		}()
	}

	for i := range pages {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	for _, p := range rendered {
		out <- p
	}

	close(out)
}
```

## Walkthrough

- `one_worker` passes under the planted code: a single sender, so the channel's per-sender ordering is the global ordering. Any test that only runs one worker proves nothing.
- `four_workers` and the rest fail immediately — the first page to arrive is whichever the scheduler let through first, and the position check catches it on page one or two.
- `TestOrderHoldsUnderUnevenWork` makes the failure structural rather than incidental: later pages are deliberately much cheaper to render, so the direct-send version emits high indices long before the early pages are finished. Ordering cannot survive by luck here.
- `TestScaleAndGoroutineCeiling` renders 100,000 pages through a pool of eight and bounds `runtime.NumGoroutine()`. This rules out the popular "one goroutine and one buffered result channel per page, received in order" design — correct on ordering, catastrophic on resources at this scale.
- `TestParallelismIsUsed` closes the other escape hatch. It instruments `render` to record the peak number of concurrent calls and requires at least two, so simply dropping the pool and rendering sequentially in the dispatch loop does not pass.
- Writes to `rendered[i]` come from different goroutines, and `-race` stays silent because no two workers ever touch the same element. `wg.Wait()` provides the happens-before edge that makes every element visible to the emitting goroutine.

## Pitfalls

- **Workers sending straight to `out`.** The planted defect: correct data, wrong sequence, and no race report to hint at it.
- **Sorting the results at the consumer.** Pushes the problem across the API boundary and forces the consumer to buffer the whole document — the opposite of streaming.
- **A goroutine plus a one-slot channel per page**, received in index order. Ordering is right; the goroutine count tracks the input and the ceiling test rejects it.
- **Adding a sequence number and reordering downstream.** More machinery, and the consumer still has to hold pages out of order.
- **Rendering sequentially to guarantee order.** Passes the ordering tests and fails `TestParallelismIsUsed` — and defeats the point of the pool.
- **Emitting inside the workers under a mutex "in order".** Workers would have to block until their turn, which converts the pool into a serial pipeline with extra steps.
- **Appending to a shared slice** instead of indexing. Concurrent `append` is a genuine data race, and the order is still wrong.
