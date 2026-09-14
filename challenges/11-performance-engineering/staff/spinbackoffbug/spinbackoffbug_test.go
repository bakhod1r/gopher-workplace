package spinbackoffbug

import (
	"testing"
	"time"
)

func TestWaitSeesAlreadySetFlag(t *testing.T) {
	var f Flag
	f.Set()
	if !f.Wait(10) {
		t.Errorf("Wait = false, want true")
	}
}

func TestWaitGivesUpWithinBudget(t *testing.T) {
	var f Flag
	done := make(chan bool, 1)
	go func() { done <- f.Wait(100) }()
	select {
	case got := <-done:
		if got {
			t.Errorf("Wait = true, want false — nobody set the flag")
		}
		if spins := f.Spins(); spins > 100 {
			t.Errorf("checked %d times, want at most 100", spins)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Wait never returned — an unbounded spin has no way out")
	}
}

func TestWaitSeesAConcurrentSet(t *testing.T) {
	var f Flag
	go func() {
		time.Sleep(10 * time.Millisecond)
		f.Set()
	}()
	if !f.Wait(1 << 20) {
		t.Errorf("Wait = false, want true — the setter must get a chance to run")
	}
}

func TestWaitBudgetOfOne(t *testing.T) {
	var f Flag
	done := make(chan bool, 1)
	go func() { done <- f.Wait(0) }()
	select {
	case got := <-done:
		if got {
			t.Errorf("Wait = true, want false")
		}
		if spins := f.Spins(); spins != 1 {
			t.Errorf("checked %d times, want 1", spins)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Wait never returned — a budget of one means one check, then give up")
	}
}
