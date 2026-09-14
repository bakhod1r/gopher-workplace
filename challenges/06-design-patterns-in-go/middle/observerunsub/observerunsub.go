// Package observerunsub — Gopher Workplace challenge.
package observerunsub

// Observer receives events.
type Observer interface {
	OnEvent(event string)
}

// ObserverFunc adapts a function to Observer.
type ObserverFunc func(event string)

// OnEvent implements Observer.
func (f ObserverFunc) OnEvent(event string) { f(event) }

// Subscription is the handle returned by Subscribe. Calling Cancel detaches the
// observer; calling it again does nothing.
type Subscription interface {
	Cancel()
}

// Subject publishes events to its subscribers.
type Subject struct {
	// TODO(candidate): store the subscribers so one can be removed by handle.
}

// NewSubject returns an empty subject.
func NewSubject() *Subject {
	// TODO(candidate): return a ready subject.
	panic("not implemented")
}

// Subscribe registers o and returns the handle used to detach it.
//
// A nil observer is not registered, and the returned handle is still safe to
// cancel. The same observer may subscribe several times; each subscription is
// independent.
func (s *Subject) Subscribe(o Observer) Subscription {
	// TODO(candidate): register and hand back a handle.
	panic("not implemented")
}

// Count reports how many subscribers are attached.
func (s *Subject) Count() int {
	// TODO(candidate): report the number of live subscribers.
	panic("not implemented")
}

// Notify sends event to every subscriber, in subscription order.
//
// Examples:
//
//	s := NewSubject()
//	sub := s.Subscribe(o)
//	s.Notify("a")   // o sees "a"
//	sub.Cancel()
//	s.Notify("b")   // o sees nothing
func (s *Subject) Notify(event string) {
	// TODO(candidate): notify the live subscribers in order.
	panic("not implemented")
}
