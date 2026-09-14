// Package futuredoubleresolvebug — Gopher Workplace challenge.
package futuredoubleresolvebug

import "sync"

// Future is the result of work running elsewhere. It resolves once; every reader
// sees the same value and error.
type Future struct {
	mu   sync.Mutex
	done chan struct{}
	val  string
	err  error
	// resolved records that the future has been settled. It is the only
	// authority on that question — the value and the error cannot answer it,
	// because "" and nil are legitimate results.
	resolved bool
}

// New returns an unresolved Future.
func New() *Future {
	return &Future{done: make(chan struct{})}
}

// Get blocks until the future resolves and returns its value and error.
func (f *Future) Get() (string, error) {
	<-f.done

	f.mu.Lock()
	defer f.mu.Unlock()
	return f.val, f.err
}

// Done reports whether the future has resolved, without blocking.
func (f *Future) Done() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.resolved
}

// Wait returns a channel closed when the future resolves.
func (f *Future) Wait() <-chan struct{} { return f.done }

// Race resolves f with whichever of the given functions finishes first. Every
// function is started, and every one of them calls Resolve when it returns —
// so all but one of those calls is a loser arriving after the race is over.
//
// This is the normal way a future gets resolved more than once: not by a bug at
// the call site, but by a design where several producers legitimately try.
func Race(f *Future, fns ...func() (string, error)) {
	for _, fn := range fns {
		go func() { f.Resolve(fn()) }()
	}
}

// CHANGE CODE BELOW THIS LINE

// Resolve settles the future with val and err, and reports whether this call did
// the settling. Losing is normal, not an error: a second Resolve must change
// nothing, wake nobody twice, and return false.
//
// A future may legitimately resolve to the zero value — an empty body, a nil
// error, both at once — so "has it been resolved?" is a question only the
// future's own bookkeeping can answer.
//
// Examples:
//
//	f.Resolve("ok", nil)        => true
//	f.Resolve("later", errBoom) => false, and Get still returns ("ok", nil)
//	// and for a future that resolves to nothing at all:
//	g.Resolve("", nil)          => true
//	g.Resolve("", nil)          => false
func (f *Future) Resolve(val string, err error) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.val != "" || f.err != nil {
		return false
	}
	f.val, f.err, f.resolved = val, err, true
	close(f.done)
	return true
}

// CHANGE CODE ABOVE THIS LINE
