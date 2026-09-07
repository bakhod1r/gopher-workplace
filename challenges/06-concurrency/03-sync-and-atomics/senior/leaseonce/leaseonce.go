// Package leaseonce — Gopher Workplace challenge.
package leaseonce

import (
	"sync"
	"sync/atomic"
)

// Lease resolves the storage endpoint the process will use for its lifetime.
// Resolution is expensive, so it happens exactly once, behind a sync.OnceFunc,
// and every request goroutine reuses the result.
type Lease struct {
	resolve  func()
	endpoint atomic.Value // string
	primary  string
	fallback string
	calls    atomic.Int64
}

// usePrimary pins the lease to the primary endpoint.
func (l *Lease) usePrimary() {
	l.calls.Add(1)
	l.endpoint.Store(l.primary)
}

// useFallback pins the lease to the standby endpoint. It is the disaster-
// recovery path, used only when the operator forces it.
func (l *Lease) useFallback() {
	l.calls.Add(1)
	l.endpoint.Store(l.fallback)
}

// NewLease returns a lease that resolves to the primary endpoint on first use.
//
// Examples:
//
//	NewLease("eu-1", "eu-2").Endpoint()  => "eu-1"
func NewLease(primary, fallback string) *Lease {
	l := &Lease{primary: primary, fallback: fallback}
	// CHANGE CODE BELOW THIS LINE
	l.resolve = sync.OnceFunc(l.useFallback)
	// CHANGE CODE ABOVE THIS LINE
	return l
}

// Endpoint returns the resolved endpoint, resolving it on the first call.
//
// Examples:
//
//	l := NewLease("eu-1", "eu-2"); l.Endpoint(); l.Endpoint()  => "eu-1", "eu-1"
func (l *Lease) Endpoint() string {
	l.resolve()
	v := l.endpoint.Load()
	if v == nil {
		return ""
	}
	return v.(string)
}

// Resolutions reports how many times the endpoint was actually resolved.
func (l *Lease) Resolutions() int64 { return l.calls.Load() }

// Failover forces the lease onto the standby endpoint.
func (l *Lease) Failover() {
	l.endpoint.Store(l.fallback)
}
