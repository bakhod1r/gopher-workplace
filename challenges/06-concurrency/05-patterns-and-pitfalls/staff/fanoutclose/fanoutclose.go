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

	// CHANGE CODE BELOW THIS LINE
	go wg.Wait()
	close(scores)
	// CHANGE CODE ABOVE THIS LINE

	return scores
}
