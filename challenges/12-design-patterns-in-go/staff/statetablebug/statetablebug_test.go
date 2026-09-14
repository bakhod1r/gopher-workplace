package statetablebug

import (
	"errors"
	"testing"
)

// ring builds a table of n states, each accepting "go" to the next and "reset"
// back to state 0. The machine cycles, so every fire in a benchmark loop is legal.
func ring(n int) []Transition {
	arcs := make([]Transition, 0, 2*n)
	name := func(i int) State { return State(rune('A'+i%26)) + State(rune('0'+i/26)) }
	for i := range n {
		arcs = append(arcs,
			Transition{From: name(i), Event: "go", To: name((i + 1) % n)},
			Transition{From: name(i), Event: "reset", To: name(0)},
		)
	}
	return arcs
}

func protocol() *Machine {
	return New("idle", []Transition{
		{From: "idle", Event: "open", To: "ready"},
		{From: "ready", Event: "send", To: "ready"},
		{From: "ready", Event: "close", To: "idle"},
	})
}

func TestLegalTransition(t *testing.T) {
	m := protocol()
	if err := m.Fire("open"); err != nil {
		t.Fatalf("Fire(\"open\") = %v, want nil", err)
	}
	if got := m.State(); got != "ready" {
		t.Errorf("State() = %q, want \"ready\"", got)
	}
}

func TestIllegalTransition(t *testing.T) {
	m := protocol()
	err := m.Fire("send")
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("Fire(\"send\") from \"idle\" = %v, want an error wrapping ErrInvalidTransition", err)
	}
	if got := m.State(); got != "idle" {
		t.Errorf("State() = %q, want \"idle\"", got)
	}
}

func TestSelfTransition(t *testing.T) {
	m := protocol()
	if err := m.Fire("open"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := m.Fire("send"); err != nil {
			t.Fatalf("Fire(\"send\") = %v, want nil", err)
		}
	}
	if got := m.State(); got != "ready" {
		t.Errorf("State() = %q, want \"ready\"", got)
	}
}

func TestUnknownState(t *testing.T) {
	m := New("nowhere", []Transition{{From: "idle", Event: "open", To: "ready"}})
	if err := m.Fire("open"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("Fire from a state with no arcs = %v, want ErrInvalidTransition", err)
	}
}

func TestEmptyTable(t *testing.T) {
	m := New("idle", nil)
	if err := m.Fire("open"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("Fire on an empty table = %v, want ErrInvalidTransition", err)
	}
}

func TestFirstDuplicateArcWins(t *testing.T) {
	m := New("a", []Transition{
		{From: "a", Event: "go", To: "first"},
		{From: "a", Event: "go", To: "second"},
	})
	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if got := m.State(); got != "first" {
		t.Errorf("State() = %q, want \"first\": the first of two identical arcs wins", got)
	}
}

func TestArcsAreCopied(t *testing.T) {
	arcs := []Transition{{From: "a", Event: "go", To: "b"}}
	m := New("a", arcs)

	arcs[0].To = "hacked"

	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if got := m.State(); got != "b" {
		t.Errorf("State() = %q, want \"b\": the machine must own its table", got)
	}
}

func TestRingCycles(t *testing.T) {
	m := New("A0", ring(8))
	for range 8 {
		if err := m.Fire("go"); err != nil {
			t.Fatalf("Fire(\"go\") = %v, want nil", err)
		}
	}
	if got := m.State(); got != "A0" {
		t.Errorf("State() = %q, want \"A0\" after a full lap", got)
	}
}

// TestFireDoesNotAllocate is the graded test. A successful Fire must perform zero
// allocations, and the cost must be flat in the size of the table: it is measured
// on a 16-state and a 512-state machine so a per-call cost that scales with the
// table cannot hide behind a small fixture.
func TestFireDoesNotAllocate(t *testing.T) {
	for _, states := range []int{16, 512} {
		m := New("A0", ring(states))

		allocs := testing.AllocsPerRun(2000, func() {
			if err := m.Fire("go"); err != nil {
				t.Fatalf("Fire(\"go\") = %v, want nil", err)
			}
		})

		if allocs > 0 {
			t.Errorf("Fire allocated %.1f objects per call on a %d-state table, want 0: the transition table must be indexed once at construction, not rebuilt per event",
				allocs, states)
		}
	}
}

// TestFireCostIsFlat pins the second half of the dial: growing the table 32x must
// not grow the per-call allocation count at all.
func TestFireCostIsFlat(t *testing.T) {
	measure := func(states int) float64 {
		m := New("A0", ring(states))
		return testing.AllocsPerRun(2000, func() { _ = m.Fire("go") })
	}

	small, large := measure(16), measure(512)
	if large > small {
		t.Errorf("Fire allocated %.1f objects per call at 16 states and %.1f at 512: the per-call cost scales with the table size",
			small, large)
	}
}

func BenchmarkFire(b *testing.B) {
	m := New("A0", ring(512))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = m.Fire("go")
	}
}
