package facadeshutdown

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func closer(name string, err error, log *[]string) Resource {
	return ResourceFunc{N: name, F: func() error {
		*log = append(*log, name)
		return err
	}}
}

func TestCloseIsReverseOrder(t *testing.T) {
	var log []string
	var s Stack
	s.Push(closer("config", nil, &log))
	s.Push(closer("db", nil, &log))
	s.Push(closer("cache", nil, &log))

	if err := s.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	want := []string{"cache", "db", "config"}
	if !slices.Equal(log, want) {
		t.Errorf("close order = %v, want %v", log, want)
	}
}

func TestCloseEmptiesTheStack(t *testing.T) {
	var log []string
	var s Stack
	s.Push(closer("db", nil, &log))

	if err := s.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	if s.Len() != 0 {
		t.Errorf("Len() = %d after Close, want 0", s.Len())
	}
}

func TestSecondCloseDoesNothing(t *testing.T) {
	var log []string
	var s Stack
	s.Push(closer("db", nil, &log))

	_ = s.Close()
	if err := s.Close(); err != nil {
		t.Errorf("second Close() = %v, want nil", err)
	}
	if len(log) != 1 {
		t.Errorf("closes = %v, want each resource closed exactly once", log)
	}
}

func TestFailureDoesNotStopShutdown(t *testing.T) {
	var log []string
	boom := errors.New("flush failed")
	var s Stack
	s.Push(closer("config", nil, &log))
	s.Push(closer("db", boom, &log))
	s.Push(closer("cache", nil, &log))

	err := s.Close()
	if err == nil {
		t.Fatal("Close() error = nil, want the db failure")
	}
	want := []string{"cache", "db", "config"}
	if !slices.Equal(log, want) {
		t.Errorf("close order = %v, want %v: a failure must not abandon the remaining resources", log, want)
	}
	if !errors.Is(err, boom) {
		t.Errorf("errors.Is(err, boom) = false for %v", err)
	}
}

func TestEveryFailureIsReported(t *testing.T) {
	var log []string
	first := errors.New("flush failed")
	second := errors.New("socket reset")
	var s Stack
	s.Push(closer("db", first, &log))
	s.Push(closer("cache", second, &log))

	err := s.Close()
	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Fatalf("Close() error = %v, want both failures joined", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "facadeshutdown: db: flush failed") {
		t.Errorf("message = %q, want it to name the db failure as \"facadeshutdown: db: flush failed\"", msg)
	}
	if !strings.Contains(msg, "facadeshutdown: cache: socket reset") {
		t.Errorf("message = %q, want it to name the cache failure as \"facadeshutdown: cache: socket reset\"", msg)
	}
}

func TestCloseEmptyStack(t *testing.T) {
	var s Stack
	if err := s.Close(); err != nil {
		t.Errorf("Close() on an empty stack = %v, want nil", err)
	}
}

func TestPushIgnoresNil(t *testing.T) {
	var s Stack
	s.Push(nil)
	if s.Len() != 0 {
		t.Errorf("Len() = %d after pushing nil, want 0", s.Len())
	}
	if err := s.Close(); err != nil {
		t.Errorf("Close() = %v, want nil", err)
	}
}
