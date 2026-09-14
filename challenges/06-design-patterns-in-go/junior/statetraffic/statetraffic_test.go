package statetraffic

import "testing"

func TestLightString(t *testing.T) {
	cases := []struct {
		light Light
		want  string
	}{
		{Green, "green"},
		{Yellow, "yellow"},
		{Red, "red"},
		{Light(9), "unknown"},
	}
	for _, c := range cases {
		if got := c.light.String(); got != c.want {
			t.Errorf("Light(%d).String() = %q, want %q", int(c.light), got, c.want)
		}
	}
}

func TestStartsGreen(t *testing.T) {
	s := NewSignal(2, 1, 3)
	if s.Light() != Green {
		t.Errorf("Light() = %v, want green", s.Light())
	}
	if s.Elapsed() != 0 {
		t.Errorf("Elapsed() = %d, want 0", s.Elapsed())
	}
	if s.Changes() != 0 {
		t.Errorf("Changes() = %d, want 0", s.Changes())
	}
}

func TestHoldsForItsDuration(t *testing.T) {
	s := NewSignal(2, 1, 3)

	s.Tick()
	if s.Light() != Green || s.Elapsed() != 1 {
		t.Fatalf("after 1 tick: %v elapsed %d, want green elapsed 1", s.Light(), s.Elapsed())
	}
	s.Tick()
	if s.Light() != Yellow || s.Elapsed() != 0 {
		t.Fatalf("after 2 ticks: %v elapsed %d, want yellow elapsed 0", s.Light(), s.Elapsed())
	}
	if s.Changes() != 1 {
		t.Errorf("Changes() = %d, want 1", s.Changes())
	}
}

func TestCycleOrder(t *testing.T) {
	s := NewSignal(1, 1, 1)
	want := []Light{Yellow, Red, Green, Yellow}
	for i, w := range want {
		s.Tick()
		if s.Light() != w {
			t.Fatalf("tick %d: Light() = %v, want %v", i+1, s.Light(), w)
		}
	}
}

func TestFullCycleReturnsToGreen(t *testing.T) {
	s := NewSignal(2, 1, 3)
	s.TickN(6)
	if s.Light() != Green {
		t.Errorf("after a full cycle Light() = %v, want green", s.Light())
	}
	if s.Elapsed() != 0 {
		t.Errorf("Elapsed() = %d, want 0", s.Elapsed())
	}
	if s.Changes() != 3 {
		t.Errorf("Changes() = %d, want 3", s.Changes())
	}
}

func TestTickNMatchesRepeatedTick(t *testing.T) {
	a, b := NewSignal(3, 2, 4), NewSignal(3, 2, 4)
	for range 17 {
		a.Tick()
	}
	b.TickN(17)
	if a.Light() != b.Light() || a.Elapsed() != b.Elapsed() || a.Changes() != b.Changes() {
		t.Errorf("TickN(17) = %v/%d/%d, 17 Ticks = %v/%d/%d",
			b.Light(), b.Elapsed(), b.Changes(), a.Light(), a.Elapsed(), a.Changes())
	}
}

func TestTickNNonPositive(t *testing.T) {
	s := NewSignal(2, 1, 3)
	s.TickN(0)
	s.TickN(-5)
	if s.Light() != Green || s.Elapsed() != 0 || s.Changes() != 0 {
		t.Errorf("TickN(0)/TickN(-5) moved the signal to %v elapsed %d changes %d",
			s.Light(), s.Elapsed(), s.Changes())
	}
}

func TestDurationsClamped(t *testing.T) {
	s := NewSignal(0, -3, 1)
	s.Tick()
	if s.Light() != Yellow {
		t.Fatalf("Light() = %v after 1 tick, want yellow: a duration below 1 clamps to 1", s.Light())
	}
	s.Tick()
	if s.Light() != Red {
		t.Fatalf("Light() = %v after 2 ticks, want red", s.Light())
	}
	s.Tick()
	if s.Light() != Green {
		t.Fatalf("Light() = %v after 3 ticks, want green", s.Light())
	}
}

func TestLongRunStaysOnCycle(t *testing.T) {
	s := NewSignal(4, 2, 6) // 12 ticks per cycle
	s.TickN(12 * 100)
	if s.Light() != Green || s.Elapsed() != 0 {
		t.Errorf("after 100 cycles: %v elapsed %d, want green elapsed 0", s.Light(), s.Elapsed())
	}
	if got := s.Changes(); got != 300 {
		t.Errorf("Changes() = %d, want 300", got)
	}
}

func TestSignalsAreIndependent(t *testing.T) {
	a, b := NewSignal(1, 1, 1), NewSignal(1, 1, 1)
	a.TickN(2)
	if b.Light() != Green {
		t.Errorf("second signal Light() = %v, want green", b.Light())
	}
}
