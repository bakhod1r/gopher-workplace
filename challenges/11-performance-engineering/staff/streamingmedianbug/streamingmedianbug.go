// Package streamingmedianbug — Gopher Workplace challenge.
package streamingmedianbug

import "container/heap"

// maxHeap orders float64 samples largest first.
type maxHeap []float64

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxHeap) Push(x any)        { *h = append(*h, x.(float64)) }
func (h *maxHeap) Pop() any          { old := *h; n := len(old); v := old[n-1]; *h = old[:n-1]; return v }
func (h maxHeap) peek() float64      { return h[0] }

// minHeap orders float64 samples smallest first.
type minHeap []float64

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(float64)) }
func (h *minHeap) Pop() any          { old := *h; n := len(old); v := old[n-1]; *h = old[:n-1]; return v }
func (h minHeap) peek() float64      { return h[0] }

// Stream keeps a running median over every latency sample pushed into it,
// using two heaps: low holds the smaller half largest-first, high holds the
// larger half smallest-first.
//
// The invariant the median read depends on: after every push, low holds
// exactly ceil(n/2) samples and high holds the rest. The middle sample of an
// odd-length stream is therefore the top of low.
type Stream struct {
	low  maxHeap
	high minHeap
}

// New returns an empty stream.
func New() *Stream { return &Stream{} }

// Len reports how many samples the stream holds.
func (s *Stream) Len() int { return s.low.Len() + s.high.Len() }

// Halves reports the sizes of the two heaps, low first. It exists so the
// balance invariant can be inspected: low must hold ceil(n/2).
func (s *Stream) Halves() (int, int) { return s.low.Len(), s.high.Len() }

// Push adds one sample in O(log n) and restores the balance invariant.
//
// Examples:
//
//	New(); Push(4); Median() => 4, true
func (s *Stream) Push(v float64) {
	if s.low.Len() == 0 || v <= s.low.peek() {
		heap.Push(&s.low, v)
	} else {
		heap.Push(&s.high, v)
	}
	// CHANGE CODE BELOW THIS LINE
	if s.low.Len() > s.high.Len() {
		heap.Push(&s.high, heap.Pop(&s.low))
	} else if s.high.Len() > s.low.Len() {
		heap.Push(&s.low, heap.Pop(&s.high))
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Median reports the current median in O(1), reading the heap tops. It
// allocates nothing: the stream is queried once per sample.
func (s *Stream) Median() (float64, bool) {
	n := s.Len()
	if n == 0 {
		return 0, false
	}
	if n%2 == 1 {
		if s.low.Len() == 0 {
			return 0, true
		}
		return s.low.peek(), true
	}
	return (s.low.peek() + s.high.peek()) / 2, true
}
