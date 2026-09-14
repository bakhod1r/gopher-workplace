// Package keyedmutex — Gopher Workplace challenge.
package keyedmutex

import (
	"sync"
	"sync/atomic"
)

// Locker serialises work per key. Two goroutines updating the same customer's
// order must not interleave, but two goroutines updating *different* customers
// have no reason to wait for each other — and one global mutex would make them.
// The registry hands out a mutex per key and, crucially, reference-counts them:
// a service with millions of customer ids cannot afford to keep a mutex alive
// for every id it has ever seen.
type Locker struct {
	mu    sync.Mutex
	locks map[string]*keyLock
	held  atomic.Int64
}

// keyLock is one key's mutex plus the number of goroutines that want it.
type keyLock struct {
	mu   sync.Mutex
	refs int
}

// NewLocker returns an empty Locker.
//
// Examples:
//
//	NewLocker().Keys() => 0
func NewLocker() *Locker {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Do runs f while holding the lock for key. Calls with the same key run one at
// a time; calls with different keys run concurrently. The key's entry is
// dropped once the last user of it is done, so the registry does not grow
// without bound.
//
// Examples:
//
//	l := NewLocker(); l.Do("cust-1", func() {}); l.Keys() => 0
func (l *Locker) Do(key string, f func()) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Keys returns how many keys currently have a lock registered.
func (l *Locker) Keys() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.locks)
}

// Held returns how many calls are inside f right now.
func (l *Locker) Held() int64 {
	return l.held.Load()
}
