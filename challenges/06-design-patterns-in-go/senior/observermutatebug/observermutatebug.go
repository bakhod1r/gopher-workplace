// Package observermutatebug — Gopher Workplace challenge.
package observermutatebug

// Observer receives events.
type Observer interface {
	OnEvent(event string)
}

// ObserverFunc adapts a function to Observer.
type ObserverFunc func(event string)

// OnEvent implements Observer.
func (f ObserverFunc) OnEvent(event string) { f(event) }

// Subject publishes events. The zero Subject is ready to use.
type Subject struct {
	observers []Observer
	ids       []int
	next      int
}

// Attach registers o and returns the id used to detach it.
func (s *Subject) Attach(o Observer) int {
	if o == nil {
		return 0
	}
	s.next++
	s.observers = append(s.observers, o)
	s.ids = append(s.ids, s.next)
	return s.next
}

// Detach removes the registration with the given id. Detaching an unknown id does
// nothing. It is legal to call Detach from inside an observer — including on an
// observer that has not been notified yet, which must then not receive the event
// currently being delivered.
func (s *Subject) Detach(id int) {
	for i, got := range s.ids {
		if got != id {
			continue
		}
		s.ids = append(s.ids[:i], s.ids[i+1:]...)
		s.observers = append(s.observers[:i], s.observers[i+1:]...)
		return
	}
}

// Count reports how many observers are attached.
func (s *Subject) Count() int { return len(s.observers) }

// Notify delivers event to every attached observer, in attachment order.
//
// Examples:
//
//	var s Subject
//	s.Attach(a); s.Attach(b)
//	s.Notify("x")  // a, then b
func (s *Subject) Notify(event string) {
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i < len(s.observers); i++ {
		s.observers[i].OnEvent(event)
	}
	// CHANGE CODE ABOVE THIS LINE
}
