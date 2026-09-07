// Package subscriberfanout — Gopher Workplace challenge.
package subscriberfanout

import (
	"sort"
	"sync"
	"sync/atomic"
)

// Topic is the in-process event bus components use to react to domain events.
// Subscriptions come and go rarely; publishing happens constantly, so the
// subscriber set sits under an RWMutex. The rule that makes it safe is that
// handlers run *outside* the lock: a handler is arbitrary code that may take a
// long time, block, or subscribe to the very topic it is handling — and any of
// those, under the lock, is a stall or a deadlock.
type Topic struct {
	mu        sync.RWMutex
	subs      map[int64]func(string)
	nextID    atomic.Int64
	published atomic.Int64
	delivered atomic.Int64
}

// NewTopic returns a Topic with no subscribers.
//
// Examples:
//
//	NewTopic().Subscribers() => 0
func NewTopic() *Topic {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Subscribe registers a handler and returns the id needed to remove it. A nil
// handler is rejected with id 0.
//
// Examples:
//
//	tp := NewTopic(); tp.Subscribe(func(string) {}) => 1
//	NewTopic().Subscribe(nil)                       => 0
func (t *Topic) Subscribe(fn func(string)) int64 {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Unsubscribe removes a handler and reports whether it was registered.
//
// Examples:
//
//	tp := NewTopic(); id := tp.Subscribe(f); tp.Unsubscribe(id) => true
//	NewTopic().Unsubscribe(99)                                  => false
func (t *Topic) Unsubscribe(id int64) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Publish delivers a message to every current subscriber and returns how many
// handlers it ran. Handlers run with no lock held, against a snapshot of the
// subscriber set taken at the moment of publication.
//
// Examples:
//
//	tp := NewTopic(); tp.Subscribe(f); tp.Publish("order.created") => 1
//	NewTopic().Publish("order.created")                            => 0
func (t *Topic) Publish(msg string) int {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Subscribers returns how many handlers are registered.
func (t *Topic) Subscribers() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.subs)
}

// IDs returns the registered subscription ids, sorted.
func (t *Topic) IDs() []int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]int64, 0, len(t.subs))
	for id := range t.subs {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Published returns how many messages were published.
func (t *Topic) Published() int64 { return t.published.Load() }

// Delivered returns how many handler invocations happened in total.
func (t *Topic) Delivered() int64 { return t.delivered.Load() }
