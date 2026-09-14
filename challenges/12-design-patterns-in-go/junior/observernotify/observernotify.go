// Package observernotify — Gopher Workplace challenge.
package observernotify

// Observer is notified when the subject publishes an event.
type Observer interface {
	OnEvent(event string)
}

// ObserverFunc adapts a function to Observer.
type ObserverFunc func(event string)

// OnEvent implements Observer.
func (f ObserverFunc) OnEvent(event string) {
	// TODO(candidate): call the function.
	panic("not implemented")
}

// Recorder is an Observer that remembers everything it was told.
type Recorder struct {
	Events []string
}

// OnEvent implements Observer.
func (r *Recorder) OnEvent(event string) {
	// TODO(candidate): record the event.
	panic("not implemented")
}

// Subject publishes events to its observers.
//
// The zero Subject is ready to use.
type Subject struct {
	observers []Observer
}

// Attach registers an observer. Nil observers are ignored. The same observer may
// be attached twice, and is then notified twice.
func (s *Subject) Attach(o Observer) {
	// TODO(candidate): record the observer.
	panic("not implemented")
}

// Count reports how many observers are attached.
func (s *Subject) Count() int {
	// TODO(candidate): report the number of observers.
	panic("not implemented")
}

// Notify sends event to every observer, in attachment order.
//
// Examples:
//
//	var s Subject
//	s.Attach(a); s.Attach(b)
//	s.Notify("started")  // a first, then b
func (s *Subject) Notify(event string) {
	// TODO(candidate): notify every observer in order.
	panic("not implemented")
}
