// Package observerslowbug — Gopher Workplace challenge.
package observerslowbug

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
// Observers are independent sinks — a metrics exporter, an audit log, a webhook —
// and one of them being slow must not delay the others. Notify therefore fans out
// concurrently and returns once every observer has been given the event.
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

// Notify delivers event to every observer and waits for all of them.
//
// Delivery is concurrent: N observers each taking d must cost about d in total,
// not N*d. Every observer still receives every event exactly once.
//
// Examples:
//
//	var s Subject
//	s.Attach(fast); s.Attach(slow)
//	s.Notify("x")  // returns once both have been called
func (s *Subject) Notify(event string) {
	s.mu.Lock()
	snapshot := append([]Observer(nil), s.observers...)
	s.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	for _, o := range snapshot {
		o.OnEvent(event)
	}
	// CHANGE CODE ABOVE THIS LINE
}
