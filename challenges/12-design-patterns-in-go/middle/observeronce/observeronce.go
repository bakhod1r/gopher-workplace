// Package observeronce — Gopher Workplace challenge.
package observeronce

// Observer receives events.
type Observer interface {
	OnEvent(event string)
}

// ObserverFunc adapts a function to Observer.
type ObserverFunc func(event string)

// OnEvent implements Observer.
func (f ObserverFunc) OnEvent(event string) { f(event) }

// Subject publishes events. The zero Subject is ready to use.
//
// Observers may be registered permanently, once, or until they decline.
type Subject struct {
	// TODO(candidate): store the registrations.
}

// Attach registers o for every event.
func (s *Subject) Attach(o Observer) {
	// TODO(candidate): register a permanent observer.
	panic("not implemented")
}

// Once registers o for the next event only: it is detached before it is called,
// so re-entrant publishing cannot deliver to it twice.
func (s *Subject) Once(o Observer) {
	// TODO(candidate): register a one-shot observer.
	panic("not implemented")
}

// While registers o for as long as pred reports true for the event. The predicate
// is consulted before delivery; the first event it rejects also detaches o, which
// then receives nothing further.
func (s *Subject) While(o Observer, pred func(event string) bool) {
	// TODO(candidate): register a conditional observer.
	panic("not implemented")
}

// Count reports how many observers are still attached.
func (s *Subject) Count() int {
	// TODO(candidate): report the number of live registrations.
	panic("not implemented")
}

// Notify delivers event to every live observer, in registration order, then drops
// the registrations that have expired.
//
// Examples:
//
//	var s Subject
//	s.Once(o)
//	s.Notify("a")  // o sees "a"
//	s.Notify("b")  // o sees nothing; Count() == 0
func (s *Subject) Notify(event string) {
	// TODO(candidate): deliver, then expire.
	panic("not implemented")
}
