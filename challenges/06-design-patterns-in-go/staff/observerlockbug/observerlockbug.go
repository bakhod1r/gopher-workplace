// Package observerlockbug — Gopher Workplace challenge.
package observerlockbug

import "sync"

// Observer receives events.
type Observer interface {
	OnEvent(event string)
}

// ObserverFunc adapts a function to Observer.
type ObserverFunc func(event string)

// OnEvent implements Observer.
func (f ObserverFunc) OnEvent(event string) { f(event) }

// Subject publishes events to its observers.
//
// Observers are allowed to call back into the subject while handling an event —
// attaching a follow-up watcher or publishing a derived event is normal — so no
// observer may run while the subject's lock is held.
type Subject struct {
	mu        sync.Mutex
	observers []Observer
}

// Attach registers o, ignoring nils.
func (s *Subject) Attach(o Observer) {
	if o == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.observers = append(s.observers, o)
}

// Count reports how many observers are attached.
func (s *Subject) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.observers)
}

// Notify delivers event to every observer attached when it was called, in
// attachment order. Observers attached during the delivery receive the next event,
// not this one.
//
// Examples:
//
//	var s Subject
//	s.Attach(ObserverFunc(func(string) { s.Attach(later) }))
//	s.Notify("x")  // must not deadlock
func (s *Subject) Notify(event string) {
	// CHANGE CODE BELOW THIS LINE
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, o := range s.observers {
		o.OnEvent(event)
	}
	// CHANGE CODE ABOVE THIS LINE
}
