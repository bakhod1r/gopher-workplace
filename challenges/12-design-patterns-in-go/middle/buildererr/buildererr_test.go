package buildererr

import (
	"errors"
	"slices"
	"testing"
)

func TestBuildValid(t *testing.T) {
	got, err := NewMail().To("a@b.co").Subject("hi").Body("hello").Build()
	if err != nil {
		t.Fatalf("Build() error = %v, want nil", err)
	}
	if !slices.Equal(got.To, []string{"a@b.co"}) || got.Subject != "hi" || got.Body != "hello" {
		t.Errorf("Build() = %+v, want {[a@b.co] hi hello}", got)
	}
}

func TestMultipleRecipients(t *testing.T) {
	got, err := NewMail().To("a@b.co").To("c@d.co").Subject("hi").Build()
	if err != nil {
		t.Fatalf("Build() error = %v, want nil", err)
	}
	if !slices.Equal(got.To, []string{"a@b.co", "c@d.co"}) {
		t.Errorf("To = %v, want [a@b.co c@d.co]", got.To)
	}
}

func TestEmptyBodyIsFine(t *testing.T) {
	if _, err := NewMail().To("a@b.co").Subject("hi").Body("").Build(); err != nil {
		t.Errorf("Build() error = %v, want nil: an empty body is legal", err)
	}
}

func TestBadAddress(t *testing.T) {
	got, err := NewMail().To("not-an-address").Subject("hi").Build()
	if !errors.Is(err, ErrBadAddress) {
		t.Fatalf("error = %v, want ErrBadAddress", err)
	}
	if got.To != nil || got.Subject != "" || got.Body != "" {
		t.Errorf("Build() = %+v, want the zero Message on failure", got)
	}
}

func TestEmptySubject(t *testing.T) {
	if _, err := NewMail().To("a@b.co").Subject("").Build(); !errors.Is(err, ErrEmptySubject) {
		t.Errorf("error = %v, want ErrEmptySubject", err)
	}
}

func TestNoRecipient(t *testing.T) {
	if _, err := NewMail().Subject("hi").Body("x").Build(); !errors.Is(err, ErrNoRecipient) {
		t.Errorf("error = %v, want ErrNoRecipient", err)
	}
}

func TestFirstErrorSticks(t *testing.T) {
	_, err := NewMail().Subject("").To("also-bad").Build()
	if !errors.Is(err, ErrEmptySubject) {
		t.Errorf("error = %v, want ErrEmptySubject: the first failure must win", err)
	}
}

func TestLaterSettersAreNoOps(t *testing.T) {
	m := NewMail().To("bad").Subject("hi").Body("body")
	if _, err := m.Build(); !errors.Is(err, ErrBadAddress) {
		t.Fatalf("error = %v, want ErrBadAddress", err)
	}
	if m.msg.Subject != "" || m.msg.Body != "" {
		t.Errorf("msg = %+v, want nothing recorded after the first failure", m.msg)
	}
}

func TestValidAddressBeforeInvalidIsDiscarded(t *testing.T) {
	_, err := NewMail().To("a@b.co").To("bad").Subject("hi").Build()
	if !errors.Is(err, ErrBadAddress) {
		t.Errorf("error = %v, want ErrBadAddress", err)
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	m := NewMail().To("a@b.co").Subject("hi")
	first, err1 := m.Build()
	second, err2 := m.Build()
	if err1 != nil || err2 != nil {
		t.Fatalf("errors = %v, %v, want nil, nil", err1, err2)
	}
	if !slices.Equal(first.To, second.To) || first.Subject != second.Subject {
		t.Errorf("Build() twice = %+v then %+v, want the same message", first, second)
	}
}
