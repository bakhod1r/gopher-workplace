package singletonclock

import (
	"testing"
	"time"
)

var base = time.Date(2026, 9, 7, 12, 0, 0, 0, time.UTC)

func TestFixed(t *testing.T) {
	c := Fixed{T: base}
	if got := c.Now(); !got.Equal(base) {
		t.Errorf("Now = %v, want %v", got, base)
	}
	if got := c.Now(); !got.Equal(base) {
		t.Errorf("second Now = %v, want %v", got, base)
	}
}

func TestStepper(t *testing.T) {
	c := &Stepper{Start: base, Step: time.Minute}

	want := []time.Time{base, base.Add(time.Minute), base.Add(2 * time.Minute)}
	for i, w := range want {
		if got := c.Now(); !got.Equal(w) {
			t.Errorf("call %d = %v, want %v", i, got, w)
		}
	}
}

func TestDefaultClockIsReal(t *testing.T) {
	before := time.Now()
	got := Now()
	after := time.Now()

	if got.Before(before.Add(-time.Second)) || got.After(after.Add(time.Second)) {
		t.Errorf("Now = %v, want something close to the real clock", got)
	}
}

func TestSetAndRestore(t *testing.T) {
	restore := Set(Fixed{T: base})
	if got := Now(); !got.Equal(base) {
		t.Errorf("Now = %v, want %v", got, base)
	}

	restore()

	if got := Now(); got.Equal(base) {
		t.Error("Now still reports the fixed time after restore")
	}
}

func TestNestedSet(t *testing.T) {
	outer := base
	inner := base.Add(time.Hour)

	restoreOuter := Set(Fixed{T: outer})
	defer restoreOuter()

	restoreInner := Set(Fixed{T: inner})
	if got := Now(); !got.Equal(inner) {
		t.Errorf("Now = %v, want %v", got, inner)
	}

	restoreInner()
	if got := Now(); !got.Equal(outer) {
		t.Errorf("after inner restore, Now = %v, want %v", got, outer)
	}
}

func TestSetNilInstallsTheRealClock(t *testing.T) {
	restore := Set(Fixed{T: base})
	defer restore()

	restoreNil := Set(nil)
	defer restoreNil()

	if got := Now(); got.Equal(base) {
		t.Error("Set(nil) left the fixed clock installed")
	}
}

func TestSince(t *testing.T) {
	restore := Set(Fixed{T: base.Add(90 * time.Second)})
	defer restore()

	if got := Since(base); got != 90*time.Second {
		t.Errorf("Since = %v, want 1m30s", got)
	}
}

func TestSinceUsesTheInstalledClock(t *testing.T) {
	restore := Set(&Stepper{Start: base, Step: time.Minute})
	defer restore()

	if got := Since(base); got != 0 {
		t.Errorf("first Since = %v, want 0", got)
	}
	if got := Since(base); got != time.Minute {
		t.Errorf("second Since = %v, want 1m", got)
	}
}
