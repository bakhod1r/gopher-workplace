// Package buildererr — Gopher Workplace challenge.
package buildererr

import (
	"errors"
	"net/mail"
)

// Sentinel errors reported by the builder.
var (
	ErrNoRecipient  = errors.New("buildererr: message has no recipient")
	ErrBadAddress   = errors.New("buildererr: invalid email address")
	ErrEmptySubject = errors.New("buildererr: subject is empty")
)

// Message is the built product.
type Message struct {
	To      []string
	Subject string
	Body    string
}

// Mail accumulates a Message across chained calls. The zero Mail is ready to use.
//
// A setter never reports failure directly — it records the first error it hits and
// every later setter becomes a no-op, so a whole chain can be written without
// checking anything until Build.
type Mail struct {
	msg Message
	err error
}

// validAddress reports whether addr is an address net/mail accepts.
func validAddress(addr string) bool {
	_, err := mail.ParseAddress(addr)
	return err == nil
}

// NewMail returns an empty builder.
func NewMail() *Mail {
	// TODO(candidate): return a fresh builder.
	panic("not implemented")
}

// To adds one recipient. An address rejected by mail.ParseAddress records
// ErrBadAddress.
func (m *Mail) To(addr string) *Mail {
	// TODO(candidate): validate, record, return m.
	panic("not implemented")
}

// Subject sets the subject. An empty subject records ErrEmptySubject.
func (m *Mail) Subject(s string) *Mail {
	// TODO(candidate): validate, record, return m.
	panic("not implemented")
}

// Body sets the body. Any body is accepted, including an empty one.
func (m *Mail) Body(s string) *Mail {
	// TODO(candidate): record, return m.
	panic("not implemented")
}

// Build returns the accumulated message.
//
// It reports the first error recorded during the chain. With no recorded error,
// a message still needs at least one recipient, so an empty To list reports
// ErrNoRecipient. On any error Build returns the zero Message.
//
// Examples:
//
//	NewMail().To("a@b.c").Subject("hi").Build()
//	  => Message{To: ["a@b.c"], Subject: "hi"}, nil
//	NewMail().To("not-an-address").Subject("hi").Build()
//	  => Message{}, ErrBadAddress
//	NewMail().Subject("hi").Build()
//	  => Message{}, ErrNoRecipient
func (m *Mail) Build() (Message, error) {
	// TODO(candidate): report the recorded error, then the missing-recipient case.
	panic("not implemented")
}
