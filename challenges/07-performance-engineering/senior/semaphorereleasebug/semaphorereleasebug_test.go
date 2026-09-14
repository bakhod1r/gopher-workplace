package semaphorereleasebug

import "testing"

func TestSuccessReturnsThePermit(t *testing.T) {
	s := NewSemaphore(1)
	if err := Do(s, func() error { return nil }); err != nil {
		t.Fatalf("Do = %v, want nil", err)
	}
	if s.Available() != 1 {
		t.Errorf("Available = %d, want 1", s.Available())
	}
}

func TestFailureReturnsThePermit(t *testing.T) {
	s := NewSemaphore(2)
	if err := Do(s, func() error { return ErrRejected }); err != ErrRejected {
		t.Fatalf("Do = %v, want ErrRejected", err)
	}
	if s.Available() != 2 {
		t.Errorf("Available = %d, want 2 — the failing task kept its permit", s.Available())
	}
}

func TestPermitsSurviveAMixedBatch(t *testing.T) {
	s := NewSemaphore(3)
	tasks := []func() error{
		func() error { return nil },
		func() error { return ErrRejected },
		func() error { return nil },
		func() error { return ErrRejected },
	}
	if got := RunAll(s, tasks); got != 2 {
		t.Errorf("RunAll = %d failures, want 2", got)
	}
	if s.Available() != s.Cap() {
		t.Errorf("Available = %d, want %d — permits leaked on the error path", s.Available(), s.Cap())
	}
}

func TestCapacityIsBoundedWhileHeld(t *testing.T) {
	s := NewSemaphore(2)
	s.Acquire()
	if s.Available() != 1 {
		t.Errorf("Available = %d, want 1 while one permit is held", s.Available())
	}
	s.Release()
	if s.Available() != 2 {
		t.Errorf("Available = %d, want 2", s.Available())
	}
}

func TestAllFailingTasksDoNotExhaustTheSemaphore(t *testing.T) {
	s := NewSemaphore(1)
	for i := 0; i < 3; i++ {
		if err := Do(s, func() error { return ErrRejected }); err != ErrRejected {
			t.Fatalf("call %d: Do = %v, want ErrRejected", i, err)
		}
	}
	if s.Available() != 1 {
		t.Errorf("Available = %d, want 1", s.Available())
	}
}
