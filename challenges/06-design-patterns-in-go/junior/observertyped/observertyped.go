// Package observertyped — Gopher Workplace challenge.
package observertyped

// Event is what the subject publishes. Every event carries a topic.
type Event interface {
	Topic() string
}

// JobStarted is published when a job begins.
type JobStarted struct{ ID string }

// Topic implements Event.
func (JobStarted) Topic() string { return "job.started" }

// JobFailed is published when a job fails.
type JobFailed struct {
	ID     string
	Reason string
}

// Topic implements Event.
func (JobFailed) Topic() string { return "job.failed" }

// Observer receives events.
type Observer interface {
	OnEvent(e Event)
}

// FailureWatcher only cares about JobFailed events.
type FailureWatcher struct {
	Reasons []string
}

// OnEvent implements Observer.
//
// Events of any other type are ignored — not recorded, not an error.
func (w *FailureWatcher) OnEvent(e Event) {
	// TODO(candidate): record only the failures.
	panic("not implemented")
}

// TopicCounter counts events per topic.
type TopicCounter struct {
	Counts map[string]int
}

// OnEvent implements Observer.
func (c *TopicCounter) OnEvent(e Event) {
	// TODO(candidate): count the event's topic, allocating the map if needed.
	panic("not implemented")
}

// Subject publishes events. The zero Subject is ready to use.
type Subject struct {
	observers []Observer
}

// Attach registers an observer, ignoring nils.
func (s *Subject) Attach(o Observer) {
	if o == nil {
		return
	}
	s.observers = append(s.observers, o)
}

// Publish sends e to every observer, in attachment order. A nil event is not
// published at all.
//
// Examples:
//
//	var s Subject
//	w := &FailureWatcher{}
//	s.Attach(w)
//	s.Publish(JobFailed{ID: "7", Reason: "timeout"})  // w.Reasons == ["timeout"]
//	s.Publish(JobStarted{ID: "8"})                    // w.Reasons unchanged
func (s *Subject) Publish(e Event) {
	// TODO(candidate): deliver the event, unless it is nil.
	panic("not implemented")
}

// PublishAll publishes every event in order, skipping nils.
func (s *Subject) PublishAll(events ...Event) {
	// TODO(candidate): publish each event.
	panic("not implemented")
}
