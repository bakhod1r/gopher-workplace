package statereentrybug

import (
	"errors"
	"slices"
	"testing"
)

// pipeline has a pass-through state "routing" whose only job is to hand the order
// on. "idle" deliberately also accepts "done" — an old arc to a dead-letter state,
// which a re-entrant event evaluated against the wrong state would take.
func pipeline() *Machine {
	return New("idle", map[State]map[Event]State{
		"idle":    {"start": "routing", "done": "broken"},
		"routing": {"done": "shipped"},
		"shipped": {"reset": "idle"},
	})
}

func TestPlainTransition(t *testing.T) {
	m := pipeline()
	if err := m.Fire("start"); err != nil {
		t.Fatalf("Fire(\"start\") = %v, want nil", err)
	}
	if got := m.State(); got != "routing" {
		t.Errorf("State() = %q, want \"routing\"", got)
	}
}

func TestIllegalTransition(t *testing.T) {
	m := pipeline()
	err := m.Fire("reset")
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("Fire(\"reset\") from \"idle\" = %v, want an error wrapping ErrInvalidTransition", err)
	}
	if got := m.State(); got != "idle" {
		t.Errorf("State() = %q, want \"idle\"", got)
	}
	if got := m.Visited(); !slices.Equal(got, []State{"idle"}) {
		t.Errorf("Visited() = %v, want [idle]: a rejected event records nothing", got)
	}
}

func TestEntryActionSeesTheNewState(t *testing.T) {
	m := pipeline()
	seen := State("<never ran>")
	m.OnEntry("routing", func() { seen = m.State() })

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if seen != "routing" {
		t.Errorf("State() seen from the entry action of \"routing\" = %q, want \"routing\": the move is committed before the action runs", seen)
	}
}

func TestEntryActionMayFireTheNextEvent(t *testing.T) {
	m := pipeline()
	m.OnEntry("routing", func() {
		if err := m.Fire("done"); err != nil {
			t.Errorf("re-entrant Fire(\"done\") from \"routing\" = %v, want nil", err)
		}
	})

	if err := m.Fire("start"); err != nil {
		t.Fatalf("Fire(\"start\") = %v, want nil", err)
	}
	if got := m.State(); got != "shipped" {
		t.Errorf("State() = %q, want \"shipped\": the outer Fire must not undo the transition its entry action made", got)
	}
	if got := m.Visited(); !slices.Equal(got, []State{"idle", "routing", "shipped"}) {
		t.Errorf("Visited() = %v, want [idle routing shipped]", got)
	}
}

func TestChainOfPassThroughStates(t *testing.T) {
	m := New("a", map[State]map[Event]State{
		"a": {"first": "b"},
		"b": {"second": "c"},
		"c": {"third": "d"},
	})
	m.OnEntry("b", func() { _ = m.Fire("second") })
	m.OnEntry("c", func() { _ = m.Fire("third") })

	if err := m.Fire("first"); err != nil {
		t.Fatalf("Fire(\"first\") = %v, want nil", err)
	}
	if got := m.State(); got != "d" {
		t.Errorf("State() = %q, want \"d\": each entry action drives the machine one state further", got)
	}
	if got := m.Visited(); !slices.Equal(got, []State{"a", "b", "c", "d"}) {
		t.Errorf("Visited() = %v, want [a b c d]", got)
	}
}

func TestVisitedRecordsEveryMove(t *testing.T) {
	m := pipeline()
	for _, e := range []Event{"start", "done", "reset"} {
		if err := m.Fire(e); err != nil {
			t.Fatalf("Fire(%q) = %v, want nil", e, err)
		}
	}
	want := []State{"idle", "routing", "shipped", "idle"}
	if got := m.Visited(); !slices.Equal(got, want) {
		t.Errorf("Visited() = %v, want %v", got, want)
	}
}

func TestVisitedIsACopy(t *testing.T) {
	m := pipeline()
	v := m.Visited()
	v[0] = "tampered"
	if got := m.Visited()[0]; got != "idle" {
		t.Errorf("Visited()[0] = %q after mutating a returned slice, want \"idle\"", got)
	}
}

func TestOnEntryReplacesAndClears(t *testing.T) {
	m := pipeline()
	first, second := 0, 0
	m.OnEntry("routing", func() { first++ })
	m.OnEntry("routing", func() { second++ })

	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if first != 0 || second != 1 {
		t.Errorf("first=%d second=%d, want 0 and 1: OnEntry replaces the action", first, second)
	}

	m.OnEntry("routing", nil)
	if err := m.Fire("done"); err != nil {
		t.Fatal(err)
	}
	if err := m.Fire("reset"); err != nil {
		t.Fatal(err)
	}
	if err := m.Fire("start"); err != nil {
		t.Fatal(err)
	}
	if second != 1 {
		t.Errorf("second = %d, want 1: OnEntry(s, nil) clears the action", second)
	}
}

func TestSelfTransitionRunsTheAction(t *testing.T) {
	m := New("a", map[State]map[Event]State{"a": {"poke": "a"}})
	n := 0
	m.OnEntry("a", func() { n++ })

	for range 3 {
		if err := m.Fire("poke"); err != nil {
			t.Fatal(err)
		}
	}
	if n != 3 {
		t.Errorf("entry action ran %d times, want 3: a self-transition is a real transition", n)
	}
	if got := m.State(); got != "a" {
		t.Errorf("State() = %q, want \"a\"", got)
	}
}

func TestTableIsCopied(t *testing.T) {
	table := map[State]map[Event]State{"idle": {"start": "routing"}}
	m := New("idle", table)

	table["idle"]["start"] = "hacked"
	delete(table, "idle")

	if err := m.Fire("start"); err != nil {
		t.Fatalf("Fire(\"start\") = %v, want nil: the machine must own its table", err)
	}
	if got := m.State(); got != "routing" {
		t.Errorf("State() = %q, want \"routing\"", got)
	}
}
