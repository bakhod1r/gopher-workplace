package stateguard

import (
	"errors"
	"testing"
)

func TestFireUnguardedTransition(t *testing.T) {
	m := New("cart", []Transition{{From: "cart", Event: "checkout", To: "paid"}})
	if err := m.Fire("checkout"); err != nil {
		t.Fatalf("Fire = %v, want nil", err)
	}
	if got := m.State(); got != "paid" {
		t.Errorf("State() = %q, want \"paid\"", got)
	}
}

func TestNoTransition(t *testing.T) {
	m := New("cart", []Transition{{From: "cart", Event: "checkout", To: "paid"}})
	err := m.Fire("refund")
	if !errors.Is(err, ErrNoTransition) {
		t.Fatalf("Fire(\"refund\") = %v, want an error wrapping ErrNoTransition", err)
	}
	if got := m.State(); got != "cart" {
		t.Errorf("State() = %q, want \"cart\"", got)
	}
}

func TestGuardChoosesTheFirstPassingArc(t *testing.T) {
	funded := false
	m := New("cart", []Transition{
		{From: "cart", Event: "checkout", To: "paid", Guard: func() bool { return funded }},
		{From: "cart", Event: "checkout", To: "declined"},
	})

	if err := m.Fire("checkout"); err != nil {
		t.Fatalf("Fire = %v, want nil", err)
	}
	if got := m.State(); got != "declined" {
		t.Errorf("State() = %q, want \"declined\": the guarded arc must be skipped", got)
	}

	funded = true
	m2 := New("cart", []Transition{
		{From: "cart", Event: "checkout", To: "paid", Guard: func() bool { return funded }},
		{From: "cart", Event: "checkout", To: "declined"},
	})
	if err := m2.Fire("checkout"); err != nil {
		t.Fatalf("Fire = %v, want nil", err)
	}
	if got := m2.State(); got != "paid" {
		t.Errorf("State() = %q, want \"paid\": the first passing arc wins", got)
	}
}

func TestEveryGuardRejects(t *testing.T) {
	m := New("cart", []Transition{
		{From: "cart", Event: "checkout", To: "paid", Guard: func() bool { return false }},
		{From: "cart", Event: "checkout", To: "declined", Guard: func() bool { return false }},
	})

	err := m.Fire("checkout")
	if !errors.Is(err, ErrGuardRejected) {
		t.Fatalf("Fire = %v, want an error wrapping ErrGuardRejected", err)
	}
	if errors.Is(err, ErrNoTransition) {
		t.Error("a rejected guard must not be reported as ErrNoTransition: the arcs existed")
	}
	if got := m.State(); got != "cart" {
		t.Errorf("State() = %q, want \"cart\"", got)
	}
}

func TestGuardsNotEvaluatedAfterOnePasses(t *testing.T) {
	second := 0
	m := New("a", []Transition{
		{From: "a", Event: "go", To: "b", Guard: func() bool { return true }},
		{From: "a", Event: "go", To: "c", Guard: func() bool { second++; return true }},
	})

	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if second != 0 {
		t.Errorf("the later guard ran %d times, want 0: evaluation stops at the first passing arc", second)
	}
}

func TestEntryActionRunsAfterTheMove(t *testing.T) {
	m := New("a", []Transition{{From: "a", Event: "go", To: "b"}})
	var seen State
	m.OnEntry("b", func() { seen = m.State() })

	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if seen != "b" {
		t.Errorf("the entry action saw State() = %q, want \"b\": the move happens first", seen)
	}
}

func TestEntryActionOfTheSourceDoesNotRun(t *testing.T) {
	m := New("a", []Transition{{From: "a", Event: "go", To: "b"}})
	ran := 0
	m.OnEntry("a", func() { ran++ })

	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if ran != 0 {
		t.Errorf("the source state's entry action ran %d times, want 0", ran)
	}
}

func TestSelfTransitionRunsTheEntryAction(t *testing.T) {
	m := New("a", []Transition{{From: "a", Event: "poke", To: "a"}})
	ran := 0
	m.OnEntry("a", func() { ran++ })

	for range 3 {
		if err := m.Fire("poke"); err != nil {
			t.Fatal(err)
		}
	}
	if ran != 3 {
		t.Errorf("entry action ran %d times, want 3: a self-transition is still a transition", ran)
	}
}

func TestNoActionOnRejection(t *testing.T) {
	m := New("a", []Transition{
		{From: "a", Event: "go", To: "b", Guard: func() bool { return false }},
	})
	ran := 0
	m.OnEntry("b", func() { ran++ })

	if err := m.Fire("go"); !errors.Is(err, ErrGuardRejected) {
		t.Fatalf("Fire = %v, want ErrGuardRejected", err)
	}
	if err := m.Fire("nope"); !errors.Is(err, ErrNoTransition) {
		t.Fatalf("Fire = %v, want ErrNoTransition", err)
	}
	if ran != 0 {
		t.Errorf("entry action ran %d times on rejected events, want 0", ran)
	}
}

func TestOnEntryReplacesAndClears(t *testing.T) {
	m := New("a", []Transition{{From: "a", Event: "go", To: "b"}, {From: "b", Event: "back", To: "a"}})
	first, second := 0, 0
	m.OnEntry("b", func() { first++ })
	m.OnEntry("b", func() { second++ })

	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if first != 0 || second != 1 {
		t.Errorf("first ran %d, second ran %d, want 0 and 1: OnEntry replaces", first, second)
	}

	m.OnEntry("b", nil)
	if err := m.Fire("back"); err != nil {
		t.Fatal(err)
	}
	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if second != 1 {
		t.Errorf("second ran %d times, want 1: OnEntry(nil) clears the action", second)
	}
}

func TestTransitionsAreCopied(t *testing.T) {
	ts := []Transition{{From: "a", Event: "go", To: "b"}}
	m := New("a", ts)
	ts[0].To = "hacked"

	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if got := m.State(); got != "b" {
		t.Errorf("State() = %q, want \"b\": the machine must own its transition list", got)
	}
}

func TestOnlyMatchingSourceStateIsConsidered(t *testing.T) {
	m := New("a", []Transition{
		{From: "z", Event: "go", To: "wrong"},
		{From: "a", Event: "go", To: "right"},
	})
	if err := m.Fire("go"); err != nil {
		t.Fatal(err)
	}
	if got := m.State(); got != "right" {
		t.Errorf("State() = %q, want \"right\"", got)
	}
}
