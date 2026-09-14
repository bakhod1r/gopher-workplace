package optgroup

import (
	"errors"
	"testing"
	"time"
)

func defaults() Config {
	return Config{Addr: "localhost:0", Timeout: 5 * time.Second, Retries: 3}
}

func TestNewDefaults(t *testing.T) {
	got, err := New()
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	if got != defaults() {
		t.Errorf("New() = %+v, want %+v", got, defaults())
	}
}

func TestNewOptions(t *testing.T) {
	got, err := New(WithAddr("db:5432"), WithTimeout(time.Second), WithRetries(0), WithTLS())
	if err != nil {
		t.Fatalf("New(...) error = %v, want nil", err)
	}
	want := Config{Addr: "db:5432", Timeout: time.Second, Retries: 0, TLS: true}
	if got != want {
		t.Errorf("New(...) = %+v, want %+v", got, want)
	}
}

func TestNewRejects(t *testing.T) {
	cases := []struct {
		name string
		opt  Option
		want error
	}{
		{"empty addr", WithAddr(""), ErrEmptyAddr},
		{"zero timeout", WithTimeout(0), ErrBadTimeout},
		{"negative retries", WithRetries(-1), ErrBadRetries},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := New(tc.opt)
			if !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
			if got != (Config{}) {
				t.Errorf("config = %+v, want the zero Config on failure", got)
			}
		})
	}
}

func TestGroupAppliesAllMembers(t *testing.T) {
	got, err := New(Group(WithRetries(7), WithTLS(), WithAddr("db:5432")))
	if err != nil {
		t.Fatalf("New(Group(...)) error = %v, want nil", err)
	}
	want := defaults()
	want.Retries, want.TLS, want.Addr = 7, true, "db:5432"
	if got != want {
		t.Errorf("New(Group(...)) = %+v, want %+v", got, want)
	}
}

func TestGroupIsAtomic(t *testing.T) {
	c := defaults()

	opt := Group(WithRetries(7), WithTLS(), WithTimeout(-1))
	err := opt(&c)

	if !errors.Is(err, ErrBadTimeout) {
		t.Fatalf("error = %v, want ErrBadTimeout", err)
	}
	if c != defaults() {
		t.Errorf("config = %+v, want %+v: a failed group must leave nothing behind", c, defaults())
	}
}

func TestGroupStopsAtFirstFailure(t *testing.T) {
	ran := false
	spy := func(*Config) error {
		ran = true
		return nil
	}
	c := defaults()
	if err := Group(WithRetries(-1), Option(spy))(&c); !errors.Is(err, ErrBadRetries) {
		t.Fatalf("error = %v, want ErrBadRetries", err)
	}
	if ran {
		t.Error("member after the failing one still ran")
	}
}

func TestGroupNests(t *testing.T) {
	inner := Group(WithRetries(2), WithTimeout(time.Minute))
	got, err := New(Group(inner, WithTLS()))
	if err != nil {
		t.Fatalf("nested Group error = %v, want nil", err)
	}
	want := defaults()
	want.Retries, want.Timeout, want.TLS = 2, time.Minute, true
	if got != want {
		t.Errorf("nested Group = %+v, want %+v", got, want)
	}
}

func TestNestedGroupFailureRollsBackEverything(t *testing.T) {
	inner := Group(WithRetries(2), WithAddr(""))
	c := defaults()
	if err := Group(WithTLS(), inner)(&c); !errors.Is(err, ErrEmptyAddr) {
		t.Fatalf("error = %v, want ErrEmptyAddr", err)
	}
	if c != defaults() {
		t.Errorf("config = %+v, want %+v: the outer group must roll back too", c, defaults())
	}
}

func TestEmptyGroupIsNoOp(t *testing.T) {
	c := defaults()
	if err := Group()(&c); err != nil {
		t.Fatalf("Group() error = %v, want nil", err)
	}
	if c != defaults() {
		t.Errorf("config = %+v, want it untouched", c)
	}
}
