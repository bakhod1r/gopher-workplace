# Closing a Channel the Producers Still Hold

## Intuition

`go wg.Wait()` starts a goroutine whose entire job is to wait, and then immediately returns to the next statement — so the close runs while every worker is still sending. On a small input the workers may finish first and the bug hides; at scale the close lands mid-stream and a send panics. The fix is not more synchronisation but putting the close *inside* the waiting goroutine, where it belongs.

## Approach

1. Launch one goroutine that first waits for the pool and then closes the result channel.
2. Do not close from the calling goroutine, which has nothing to wait on.
3. Keep `wg.Add` before each `go`, so the counter can never be observed at zero early.
4. The caller's `range` then ends exactly when the last worker has sent.

## Solution

```go
// Package fanoutclose — Gopher Workplace challenge.
package fanoutclose

import "sync"

// Score computes one document's relevance score.
type Score func(doc int) int

// ScoreDocuments fans the scoring work out over a fixed pool and streams the
// scores back on a channel the caller ranges over. The channel is the producers'
// to close, and it may only be closed once *every* producer has finished with
// it — a close observed by a producer still holding the channel is a panic, not
// a lost value.
//
// Examples:
//
//	ScoreDocuments(1_000, 8, score) => 1_000 scores, channel closed
//	ScoreDocuments(0, 8, score)     => no scores, channel closed
//	ScoreDocuments(1_000, 1, score) => 1_000 scores from one worker
func ScoreDocuments(docs, workers int, score Score) <-chan int {
	if workers < 1 {
		workers = 1
	}

	queue := make(chan int, workers)
	scores := make(chan int, workers)

	go func() {
		defer close(queue)
		for doc := 0; doc < docs; doc++ {
			queue <- doc
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for doc := range queue {
				scores <- score(doc)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(scores)
	}()

	return scores
}
```

## Walkthrough

- `TestScoreDocumentsAtScale` starts eight workers over 100,000 documents.
- `go wg.Wait()` returns instantly; `close(scores)` runs while the workers are still in their send loop, and the next send panics.
- Even without the panic, the caller's `range` would end early and the checksum would be wrong.
- Moving both statements into one goroutine makes the close strictly ordered after `wg.Done` from every worker, and all 100,000 scores arrive.

## Pitfalls

- The defect: `go wg.Wait()` followed by `close(scores)` closes the channel while producers are still sending. Fix: wait and close inside the same goroutine.
- Closing from the consumer side, which cannot know whether a producer is mid-send.
- `wg.Add(1)` inside the worker goroutine, which lets `Wait` observe zero before any worker starts.
- Recovering from the panic instead of ordering the close — the values are still lost.
