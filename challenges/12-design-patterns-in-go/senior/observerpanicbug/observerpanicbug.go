// Package observerpanicbug — Gopher Workplace challenge.
package observerpanicbug

import "fmt"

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
// Observers are third-party plugins: one of them misbehaving must not stop the
// others from being told, and must not take the publisher down.
type Subject struct {
	observers []Observer

	// Failures collects one entry per observer that panicked, in the form
	// "observer N: <recovered value>", with N the observer's zero-based position.
	Failures []string
}

// Attach registers o, ignoring nils.
func (s *Subject) Attach(o Observer) {
	if o == nil {
		return
	}
	s.observers = append(s.observers, o)
}

// Count reports how many observers are attached.
func (s *Subject) Count() int { return len(s.observers) }

// Notify delivers event to every observer, in attachment order.
//
// A panicking observer is contained: the panic is recovered, recorded in Failures,
// and delivery continues with the next observer. The observer stays attached.
//
// Examples:
//
//	var s Subject
//	s.Attach(good); s.Attach(panicking); s.Attach(alsoGood)
//	s.Notify("x")  // all three called; Failures has one entry
func (s *Subject) Notify(event string) {
	for i, o := range s.observers {
		// CHANGE CODE BELOW THIS LINE
		func() {
			defer func() {
				if r := recover(); r != nil {
					s.Failures = append(s.Failures, fmt.Sprintf("observer %d: %v", i, r))
				}
			}()
		}()
		o.OnEvent(event)
		// CHANGE CODE ABOVE THIS LINE
	}
}
