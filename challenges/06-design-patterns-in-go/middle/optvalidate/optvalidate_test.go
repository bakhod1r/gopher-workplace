package optvalidate

import (
	"errors"
	"testing"
	"time"
)

func TestNewDefaults(t *testing.T) {
	got, err := New()
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	want := Client{BaseURL: "http://localhost", Timeout: 5 * time.Second, Retries: 3}
	if *got != want {
		t.Errorf("New() = %+v, want %+v", *got, want)
	}
}

func TestNewValidOptions(t *testing.T) {
	got, err := New(WithBaseURL("https://api.example.com"), WithTimeout(2*time.Second), WithRetries(0))
	if err != nil {
		t.Fatalf("New(...) error = %v, want nil", err)
	}
	want := Client{BaseURL: "https://api.example.com", Timeout: 2 * time.Second, Retries: 0}
	if *got != want {
		t.Errorf("New(...) = %+v, want %+v", *got, want)
	}
}

func TestNewRejects(t *testing.T) {
	cases := []struct {
		name string
		opt  Option
		want error
	}{
		{"empty url", WithBaseURL(""), ErrEmptyBaseURL},
		{"zero timeout", WithTimeout(0), ErrBadTimeout},
		{"negative timeout", WithTimeout(-time.Second), ErrBadTimeout},
		{"negative retries", WithRetries(-1), ErrBadRetries},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := New(tc.opt)
			if !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
			if got != nil {
				t.Errorf("client = %+v, want nil on failure", got)
			}
		})
	}
}

func TestNewStopsAtFirstFailure(t *testing.T) {
	ran := false
	spy := func(*Client) error {
		ran = true
		return nil
	}
	_, err := New(WithTimeout(-1), Option(spy))
	if !errors.Is(err, ErrBadTimeout) {
		t.Fatalf("error = %v, want ErrBadTimeout", err)
	}
	if ran {
		t.Error("option after the failing one still ran; construction must abort")
	}
}

func TestNewReportsFirstError(t *testing.T) {
	_, err := New(WithRetries(-1), WithTimeout(0))
	if !errors.Is(err, ErrBadRetries) {
		t.Errorf("error = %v, want the first failure (ErrBadRetries)", err)
	}
}

func TestNewLastOptionWins(t *testing.T) {
	got, err := New(WithRetries(1), WithRetries(7))
	if err != nil {
		t.Fatalf("New(...) error = %v, want nil", err)
	}
	if got.Retries != 7 {
		t.Errorf("Retries = %d, want 7", got.Retries)
	}
}
