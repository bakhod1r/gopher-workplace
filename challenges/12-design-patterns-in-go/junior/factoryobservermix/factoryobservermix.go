// Package factoryobservermix — Gopher Workplace challenge.
package factoryobservermix

import "errors"

var (
	// ErrUnknownKind is returned by NewHandler for a handler kind nobody builds.
	ErrUnknownKind = errors.New("factoryobservermix: unknown handler kind")
	// ErrNilHandler is returned by Subscribe for a nil handler.
	ErrNilHandler = errors.New("factoryobservermix: handler must not be nil")
	// ErrNilRecorder is returned by NewHandler when the recorder is nil.
	ErrNilRecorder = errors.New("factoryobservermix: recorder must not be nil")
)

// Event is what happens.
type Event struct {
	Kind    string
	Payload string
}

// Handler reacts to an event. It is the observer interface: the subject calls
// it and never learns what it did.
type Handler interface {
	Handle(e Event)
}

// HandlerFunc adapts a plain function to Handler.
type HandlerFunc func(e Event)

// Handle implements Handler.
func (f HandlerFunc) Handle(e Event) { f(e) }

// Recorder is where the built-in handlers put what they see, so a test — or an
// admin page — can read it back.
type Recorder struct {
	Lines []string
	Count int
}

// NewHandler builds a handler by name. The names are configuration values:
// which observers a deployment attaches is decided in a config file, not in
// code, which is exactly the job a factory does.
//
//	"log"    — appends "<kind>: <payload>" to rec.Lines
//	"upper"  — appends the payload, uppercased (ASCII)
//	"count"  — increments rec.Count and records nothing
//
// An unknown name is ErrUnknownKind with a nil Handler; a nil recorder is
// ErrNilHandler's sibling — it is refused with ErrNilRecorder, because a handler
// with nowhere to write is a handler that will panic on its first event.
//
// Examples:
//
//	h, _ := NewHandler("log", rec)
//	h.Handle(Event{"order", "42"})   // rec.Lines == ["order: 42"]
//	NewHandler("mystery", rec)       => nil, ErrUnknownKind
func NewHandler(kind string, rec *Recorder) (Handler, error) {
	// TODO(candidate): build the handler for the kind, or refuse the name.
	panic("not implemented")
}

// Subject keeps observers and notifies them.
type Subject struct {
	handlers []Handler
}

// NewSubject returns a subject with no observers.
func NewSubject() *Subject {
	return &Subject{}
}

// Count reports how many observers are attached.
func (s *Subject) Count() int {
	// TODO(candidate): report the number of attached observers.
	panic("not implemented")
}

// Subscribe attaches h and reports whether it could. A nil handler is refused
// with ErrNilHandler rather than attached and panicked on later.
//
// Examples:
//
//	s.Subscribe(h)    => nil
//	s.Subscribe(nil)  => ErrNilHandler
func (s *Subject) Subscribe(h Handler) error {
	// TODO(candidate): attach the handler, refusing a nil one.
	panic("not implemented")
}

// SubscribeKind builds a handler with the factory and attaches it. This is where
// the two patterns meet: configuration names a kind, the factory turns it into a
// handler, the subject never knows which kind it got.
//
// A kind the factory refuses is not attached.
//
// Examples:
//
//	s.SubscribeKind("log", rec)      => nil, Count() == 1
//	s.SubscribeKind("mystery", rec)  => ErrUnknownKind, Count() unchanged
func (s *Subject) SubscribeKind(kind string, rec *Recorder) error {
	// TODO(candidate): build it, then attach it — and attach nothing on failure.
	panic("not implemented")
}

// Notify hands e to every observer, in subscription order, and reports how many
// were called.
//
// Examples:
//
//	s.Notify(Event{"order", "42"})  => 2
func (s *Subject) Notify(e Event) int {
	// TODO(candidate): call every observer in order.
	panic("not implemented")
}
