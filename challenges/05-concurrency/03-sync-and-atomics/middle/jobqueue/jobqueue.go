// Package jobqueue — Gopher Workplace challenge.
package jobqueue

import "sync"

// Job is one unit of background work handed to a worker pool.
type Job struct {
	ID       string
	Priority int
}

// Queue is the bounded hand-off buffer between the HTTP handlers that enqueue
// background jobs and the worker pool that runs them. It is bounded on
// purpose: when workers fall behind, producers must block instead of letting
// the backlog eat the heap. Two condition variables share one mutex — one for
// "there is room", one for "there is work" — so a producer waking up never
// wakes the other producers by mistake.
type Queue struct {
	mu       sync.Mutex
	notFull  *sync.Cond
	notEmpty *sync.Cond
	items    []Job
	capacity int
	closed   bool
}

// NewQueue returns a Queue holding at most capacity jobs. A capacity of zero
// or less collapses to one.
//
// Examples:
//
//	NewQueue(4).Len()  => 0
//	NewQueue(0).Cap()  => 1
func NewQueue(capacity int) *Queue {
	// TODO(candidate): build the Queue and attach both Conds to its mutex.
	panic("not implemented")
}

// Push appends a job, blocking while the queue is full. It reports false
// immediately if the queue is closed, and never blocks on a closed queue.
//
// Examples:
//
//	q := NewQueue(2); q.Push(Job{ID: "a"})            => true
//	q := NewQueue(2); q.Close(); q.Push(Job{ID: "a"}) => false
func (q *Queue) Push(job Job) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Pop removes and returns the oldest job, blocking while the queue is empty.
// It reports false only when the queue is both empty and closed, so a closed
// queue still drains every job already in it.
//
// Examples:
//
//	q := NewQueue(2); q.Push(Job{ID: "a"}); q.Pop() => Job{ID: "a"}, true
//	q := NewQueue(2); q.Close(); q.Pop()            => Job{}, false
func (q *Queue) Pop() (Job, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Close marks the queue closed and wakes every blocked producer and consumer.
// Closing twice is harmless.
//
// Examples:
//
//	q := NewQueue(2); q.Close(); q.Close(); q.Push(Job{}) => false
func (q *Queue) Close() {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Len returns how many jobs are waiting.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// Cap returns the queue's bound.
func (q *Queue) Cap() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.capacity
}
