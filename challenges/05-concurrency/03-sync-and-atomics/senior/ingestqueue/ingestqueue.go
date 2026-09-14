// Package ingestqueue — Gopher Workplace challenge.
package ingestqueue

import (
	"sync"
	"sync/atomic"
)

// Queue is the hand-off buffer between the ingest listeners and the parser
// pool. Consumers block on a condition variable while it is empty.
type Queue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	items   []string
	waiting atomic.Int64
}

// NewQueue returns an empty queue.
func NewQueue() *Queue {
	q := &Queue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

// Push appends a payload and wakes one waiting consumer.
//
// Examples:
//
//	q.Push("evt-1"); q.Len()  => 1
func (q *Queue) Push(item string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
	q.cond.Signal()
}

// Pop blocks until a payload is available and returns it.
//
// Examples:
//
//	q.Push("evt-1"); q.Pop()  => "evt-1"
func (q *Queue) Pop() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.waiting.Add(1)
	// CHANGE CODE BELOW THIS LINE
	for len(q.items) == 0 {
		q.mu.Unlock()
		q.cond.Wait()
		q.mu.Lock()
	}
	// CHANGE CODE ABOVE THIS LINE
	q.waiting.Add(-1)
	item := q.items[0]
	q.items = q.items[1:]
	return item
}

// Len reports the queue depth.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// Waiting reports how many consumers are parked in Pop.
func (q *Queue) Waiting() int64 { return q.waiting.Load() }
