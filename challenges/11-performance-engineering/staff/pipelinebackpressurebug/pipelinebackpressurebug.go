// Package pipelinebackpressurebug — Gopher Workplace challenge.
package pipelinebackpressurebug

import "sync"

// Stage is one step of a streaming pipeline. Its hand-off channel is sized
// from a configured limit so that a fast producer is forced to wait for a slow
// consumer instead of buffering the whole stream in memory.
type Stage struct {
	ch    chan int
	limit int
	// peak is the largest number of items the channel held at once.
	peak int
	mu   sync.Mutex
}

// NewStage builds a stage for a stream of n items whose hand-off buffer must
// never exceed limit, whatever n is. A limit of zero or less is treated as one.
//
// Examples:
//
//	NewStage(10, 4).BufferCap()      => 4
//	NewStage(100000, 4).BufferCap()  => 4
//	NewStage(2, 4).BufferCap()       => 2
func NewStage(n, limit int) *Stage {
	l := max(limit, 1)
	// CHANGE CODE BELOW THIS LINE
	return &Stage{ch: make(chan int, n), limit: l}
	// CHANGE CODE ABOVE THIS LINE
}

// BufferCap reports the capacity of the hand-off channel.
func (s *Stage) BufferCap() int { return cap(s.ch) }

// Limit reports the configured buffer ceiling.
func (s *Stage) Limit() int { return s.limit }

// Peak reports the largest queue depth observed while Run was executing.
func (s *Stage) Peak() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.peak
}

// Run streams in through the stage, applying f to every item, and returns the
// results in input order. The producer is deliberately faster than the
// consumer, so a stage with no backpressure buffers the whole stream.
//
// Examples:
//
//	NewStage(3, 2).Run([]int{1, 2, 3}, func(v int) int { return v * 2 }) => [2 4 6]
func (s *Stage) Run(in []int, f func(int) int) []int {
	out := make([]int, 0, len(in))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, v := range in {
			s.ch <- v
			s.mu.Lock()
			s.peak = max(s.peak, len(s.ch))
			s.mu.Unlock()
		}
		close(s.ch)
	}()
	for v := range s.ch {
		out = append(out, f(v))
	}
	wg.Wait()
	return out
}
