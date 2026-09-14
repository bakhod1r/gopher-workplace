// Package poolresetbug — Gopher Workplace challenge.
package poolresetbug

import "sync"

// Request is the pooled object: one in-flight request's scratch space. It is
// borrowed at the start of a request and returned at the end, so whatever the
// previous request wrote is still in it when the next one arrives.
type Request struct {
	// Body is the scratch buffer. Its capacity is the reason to pool at all.
	Body []byte
	// TenantID names the customer the request belongs to.
	TenantID string
	// Headers carries the request's metadata — including credentials.
	Headers map[string]string
	// Trace collects the spans the request opened.
	Trace []string
}

// AddHeader records a header on r.
func (r *Request) AddHeader(k, v string) {
	if r.Headers == nil {
		r.Headers = make(map[string]string, 4)
	}
	r.Headers[k] = v
}

// Pool hands out Requests and takes them back. Created reports how many it has
// had to allocate, which is the number pooling exists to hold down.
type Pool struct {
	mu      sync.Mutex
	free    []*Request
	created int
}

// NewPool returns an empty pool.
func NewPool() *Pool { return &Pool{} }

// Created reports how many Requests the pool has ever allocated.
func (p *Pool) Created() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.created
}

// Idle reports how many Requests are parked right now.
func (p *Pool) Idle() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.free)
}

// Get returns a Request ready for use, reusing a parked one when there is one.
func (p *Pool) Get() *Request {
	p.mu.Lock()
	defer p.mu.Unlock()

	if n := len(p.free); n > 0 {
		r := p.free[n-1]
		p.free[n-1] = nil
		p.free = p.free[:n-1]
		return r
	}
	p.created++
	return &Request{}
}

// Put returns r to the pool for reuse. The pool resets it on the way in, so a
// caller cannot leak its data into the next caller by forgetting to.
func (p *Pool) Put(r *Request) {
	if r == nil {
		return
	}
	r.Reset()

	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, r)
}

// Handle borrows a Request, runs fn against it, and always returns it.
func (p *Pool) Handle(fn func(r *Request)) {
	r := p.Get()
	defer p.Put(r)
	fn(r)
}

// CHANGE CODE BELOW THIS LINE

// Reset returns r to the state a fresh Request would be in, so that nothing one
// request wrote can be observed by the next one that borrows it.
//
// The capacity of Body is deliberately kept: reusing the allocated array is the
// entire point of the pool. Everything a caller can put *into* a Request —
// every field, including the ones added after this function was written — has to
// be gone.
//
// Examples:
//
//	r.TenantID = "acme"
//	r.AddHeader("authorization", "Bearer secret")
//	r.Body = append(r.Body, "payload"...)
//	r.Reset()
//	r.TenantID        => ""
//	len(r.Headers)    => 0
//	len(r.Body)       => 0
//	cap(r.Body)       => unchanged
func (r *Request) Reset() {
	r.Body = r.Body[:0]
	r.TenantID = ""
	r.Trace = r.Trace[:0]
}

// CHANGE CODE ABOVE THIS LINE
