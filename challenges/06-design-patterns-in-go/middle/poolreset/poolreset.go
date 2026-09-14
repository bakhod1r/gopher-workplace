// Package poolreset — Gopher Workplace challenge.
package poolreset

// Buffer is the pooled object: a scratch buffer plus the bookkeeping a request
// wrote into it. Everything a caller can put into a Buffer has to be cleared
// before the next caller sees it, or one request reads another's data.
type Buffer struct {
	// Data is the scratch space. Its capacity is the reason to pool at all, so
	// resetting must keep the capacity and drop only the contents.
	Data []byte
	// Owner names the request that borrowed the buffer.
	Owner string
	// Tags is set by some callers and left nil by others — a nil map and an
	// emptied map are both acceptable after a reset, a *stale* map is not.
	Tags map[string]string
	// Errs collects problems seen while the buffer was in use.
	Errs []error
}

// Reset returns b to the state a fresh Buffer would be in for the next caller,
// while keeping the allocated capacity of Data.
//
// Examples:
//
//	b := &Buffer{Data: append(make([]byte, 0, 64), "hello"...), Owner: "req-1"}
//	b.Reset()
//	len(b.Data)  => 0
//	cap(b.Data)  => 64   // the capacity is the point of pooling
//	b.Owner      => ""
func (b *Buffer) Reset() {
	// TODO(candidate): clear every field for the next caller, keeping capacity.
	panic("not implemented")
}

// Pool hands out Buffers and takes them back. It keeps a free list rather than
// allocating per request: Created reports how many Buffers it has ever had to
// build, which is the number pooling is meant to hold down.
type Pool struct {
	free    []*Buffer
	created int
}

// NewPool returns an empty pool.
func NewPool() *Pool { return &Pool{} }

// Created reports how many Buffers the pool has ever allocated.
func (p *Pool) Created() int { return p.created }

// Idle reports how many Buffers are parked in the pool right now.
func (p *Pool) Idle() int { return len(p.free) }

// Get returns a Buffer ready for use. It reuses an idle one when there is one,
// most recently returned first, and otherwise allocates — counting the
// allocation. A Buffer handed out by Get is always clean.
//
// Examples:
//
//	p := NewPool()
//	b := p.Get()   // Created() == 1, Idle() == 0
//	p.Put(b)       // Idle() == 1
//	p.Get()        // the same buffer, still Created() == 1
func (p *Pool) Get() *Buffer {
	// TODO(candidate): reuse an idle buffer, or allocate one and count it.
	panic("not implemented")
}

// Put returns b to the pool for reuse. The pool resets b on the way in, so a
// caller cannot leak its data into the next caller by forgetting to. A nil
// Buffer is ignored.
//
// After Put the caller must not touch b — but the pool cannot enforce that, so
// resetting on Put also means the next Get is clean regardless.
//
// Examples:
//
//	b.Owner = "req-1"; p.Put(b)
//	p.Get().Owner  => ""
//	p.Put(nil)     // no-op, no panic
func (p *Pool) Put(b *Buffer) {
	// TODO(candidate): reset the buffer and park it, ignoring nil.
	panic("not implemented")
}

// WithBuffer borrows a buffer, hands it to fn, and returns it to the pool
// afterwards — including when fn panics, because a pool that only refills on the
// happy path drains under load.
//
// Examples:
//
//	p.WithBuffer(func(b *Buffer) { b.Data = append(b.Data, "x"...) })
//	p.Idle()  => 1
func (p *Pool) WithBuffer(fn func(b *Buffer)) {
	// TODO(candidate): borrow, run fn, and always give the buffer back.
	panic("not implemented")
}
