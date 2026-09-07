// Package backpressuredrop — Gopher Workplace challenge.
package backpressuredrop

import "sync"

// Queue is the hand-off between the ingest listener and the writer. The writer
// is the slow side, and when it falls behind the listener must *slow down* —
// backpressure is how the load reaches the sender, which is the only component
// that can do anything about it.
//
// The one thing the queue may not do is grow. Its capacity is the memory the
// process budgeted for buffering; anything beyond that is an out-of-memory kill
// that loses everything buffered, not just the excess.
type Queue struct {
	ch chan int

	mu       sync.Mutex
	overflow []int
}

// NewQueue returns a queue buffering at most capacity records.
func NewQueue(capacity int) *Queue {
	return &Queue{ch: make(chan int, capacity)}
}

// Buffered reports how many records are waiting in the queue itself.
func (q *Queue) Buffered() int { return len(q.ch) }

// Overflowed reports how many records are being held outside the queue's
// capacity.
func (q *Queue) Overflowed() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.overflow)
}

// Push hands a record to the writer, waiting if the queue is full.
//
// Examples:
//
//	capacity 8, writer stalled  => the 9th Push blocks until the writer drains
func (q *Queue) Push(v int) {
	// CHANGE CODE BELOW THIS LINE
	select {
	case q.ch <- v:
	default:
		// The writer is behind. Hold the record aside rather than making the
		// listener wait.
		q.mu.Lock()
		q.overflow = append(q.overflow, v)
		q.mu.Unlock()
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Pop takes the next record for the writer.
func (q *Queue) Pop() int {
	v := <-q.ch

	q.mu.Lock()
	if len(q.overflow) > 0 {
		next := q.overflow[0]
		q.overflow = q.overflow[1:]
		q.mu.Unlock()
		q.ch <- next
		return v
	}
	q.mu.Unlock()

	return v
}
