// Package queuecond — Gopher Workplace challenge.
package queuecond

import "sync"

// Queue is the hand-off between the ingest listeners and the worker pool. Pop
// blocks until an item is available; several workers may be blocked at once
// and Push wakes them with Broadcast.
type Queue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	items   []string
	closed  bool
	waiting int
}

// NewQueue returns an empty queue.
func NewQueue() *Queue {
	q := &Queue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

// Push appends an item and wakes the waiting workers.
func (q *Queue) Push(item string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.items = append(q.items, item)
	q.cond.Broadcast()
}

// Close ends the queue: blocked workers wake and get false.
func (q *Queue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.closed = true
	q.cond.Broadcast()
}

// Pop blocks until an item is available and returns it. It returns "" and
// false once the queue is closed and drained.
//
// Examples:
//
//	Push("a"); Pop()  => "a", true
//	Close(); Pop()    => "", false
func (q *Queue) Pop() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.waiting++
	// CHANGE CODE BELOW THIS LINE
	if len(q.items) == 0 && !q.closed {
		q.cond.Wait()
	}
	// CHANGE CODE ABOVE THIS LINE
	q.waiting--

	if len(q.items) == 0 {
		return "", false
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item, true
}
