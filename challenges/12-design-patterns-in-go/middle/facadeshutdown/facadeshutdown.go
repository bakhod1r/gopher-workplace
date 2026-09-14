// Package facadeshutdown — Gopher Workplace challenge.
package facadeshutdown

// Resource is one thing the facade owns and must close.
type Resource interface {
	// Name identifies the resource in error messages.
	Name() string
	// Close releases it.
	Close() error
}

// ResourceFunc adapts a name and a function to Resource.
type ResourceFunc struct {
	N string
	F func() error
}

// Name implements Resource.
func (r ResourceFunc) Name() string { return r.N }

// Close implements Resource.
func (r ResourceFunc) Close() error { return r.F() }

// Stack is the facade over shutdown. Resources are pushed in the order they were
// opened and released in the opposite order.
type Stack struct {
	resources []Resource
}

// Push registers a resource that has just been opened. Nil resources are ignored.
func (s *Stack) Push(r Resource) {
	if r == nil {
		return
	}
	s.resources = append(s.resources, r)
}

// Len reports how many resources are still registered.
func (s *Stack) Len() int { return len(s.resources) }

// Close releases every registered resource in the reverse of the order it was
// pushed, so a resource is always closed before the one it was opened on top of.
//
// A failing Close does not stop the shutdown: every remaining resource is still
// closed. Each failure is wrapped with its resource's name
// ("facadeshutdown: <name>: <error>") and all of them are returned together via
// errors.Join, so errors.Is finds any of them. Close reports nil when every
// resource closed cleanly.
//
// Close is idempotent: after the first call the stack is empty, and a second
// Close closes nothing and returns nil.
//
// Examples:
//
//	s.Push(db); s.Push(cache); s.Close()   // closes cache, then db
//	s.Len()                                => 0
//	s.Close()                              => nil
func (s *Stack) Close() error {
	// TODO(candidate): close in reverse order, joining every failure.
	panic("not implemented")
}
