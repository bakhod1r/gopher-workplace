package semaphorereleasebug

import (
	"errors"
	"testing"
)

var errBoom = errors.New("boom")

func TestDoReleasesOnSuccess(t *testing.T) {
	s := NewSem(2)
	if err := s.Do(func() error { return nil }); err != nil {
		t.Fatalf("Do = %v, want nil", err)
	}
	if s.Free() != 2 {
		t.Errorf("Free = %d, want 2", s.Free())
	}
}

func TestDoReleasesOnError(t *testing.T) {
	s := NewSem(2)
	if err := s.Do(func() error { return errBoom }); !errors.Is(err, errBoom) {
		t.Fatalf("Do = %v, want errBoom", err)
	}
	if s.Free() != 2 {
		t.Errorf("Free = %d, want 2 — a failing task must give its slot back", s.Free())
	}
}

func TestDoSurvivesRepeatedFailures(t *testing.T) {
	s := NewSem(1)
	for i := 0; i < 3; i++ {
		if err := s.Do(func() error { return errBoom }); !errors.Is(err, errBoom) {
			t.Fatalf("call %d: Do = %v, want errBoom — the pool must not run dry", i, err)
		}
	}
}

func TestDoReleasesOnPanic(t *testing.T) {
	s := NewSem(1)
	func() {
		defer func() { recover() }()
		s.Do(func() error { panic("kaboom") })
	}()
	if s.Free() != 1 {
		t.Errorf("Free = %d, want 1 — a panicking task must give its slot back", s.Free())
	}
}

func TestDoRejectsWhenFull(t *testing.T) {
	s := NewSem(1)
	err := s.Do(func() error {
		return s.Do(func() error { return nil })
	})
	if !errors.Is(err, ErrRejected) {
		t.Errorf("Do = %v, want ErrRejected", err)
	}
}

func TestDoZeroSlots(t *testing.T) {
	s := NewSem(0)
	if err := s.Do(func() error { return nil }); !errors.Is(err, ErrRejected) {
		t.Errorf("Do = %v, want ErrRejected", err)
	}
}
