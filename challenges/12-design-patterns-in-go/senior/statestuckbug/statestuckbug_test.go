package statestuckbug

import (
	"errors"
	"slices"
	"testing"
)

func order() *Machine {
	return New("new", map[State]map[Event]State{
		"new":     {"pay": "paid", "cancel": "cancelled"},
		"paid":    {"ship": "shipped", "cancel": "cancelled"},
		"shipped": {"pay": "paid"}, // a stale arc the table never cleaned up
	}, []State{"shipped", "cancelled"})
}

func TestStartState(t *testing.T) {
	m := order()
	if got := m.State(); got != "new" {
		t.Errorf("State() = %q, want \"new\"", got)
	}
	if m.Done() {
		t.Error("Done() = true at the start state, want false")
	}
}

func TestLegalTransition(t *testing.T) {
	m := order()
	if err := m.Fire("pay"); err != nil {
		t.Fatalf("Fire(\"pay\") = %v, want nil", err)
	}
	if got := m.State(); got != "paid" {
		t.Errorf("State() = %q, want \"paid\"", got)
	}
}

func TestMovingIntoTerminalSucceeds(t *testing.T) {
	m := order()
	if err := m.Fire("pay"); err != nil {
		t.Fatalf("Fire(\"pay\") = %v, want nil", err)
	}
	err := m.Fire("ship")
	if err != nil {
		t.Fatalf("Fire(\"ship\") = %v, want nil: entering a terminal state is a normal, successful transition", err)
	}
	if got := m.State(); got != "shipped" {
		t.Errorf("State() = %q, want \"shipped\"", got)
	}
	if !m.Done() {
		t.Error("Done() = false after reaching \"shipped\", want true")
	}
}

func TestTerminalStateAcceptsNothing(t *testing.T) {
	m := order()
	if err := m.Fire("cancel"); err != nil {
		t.Fatalf("Fire(\"cancel\") = %v, want nil", err)
	}
	if got := m.State(); got != "cancelled" {
		t.Fatalf("State() = %q, want \"cancelled\"", got)
	}

	err := m.Fire("pay")
	if err == nil {
		t.Fatal("Fire(\"pay\") from a terminal state = nil, want an error wrapping ErrTerminal")
	}
	if !errors.Is(err, ErrTerminal) {
		t.Errorf("error %v does not wrap ErrTerminal", err)
	}
	if got := m.State(); got != "cancelled" {
		t.Errorf("State() = %q, want \"cancelled\": a terminal machine must never move again", got)
	}
}

func TestTerminalWinsOverAStaleArc(t *testing.T) {
	m := order()
	if err := m.Fire("pay"); err != nil {
		t.Fatal(err)
	}
	if err := m.Fire("ship"); err != nil {
		t.Fatal(err)
	}

	// "shipped" is terminal, but the table still lists shipped -pay-> paid.
	err := m.Fire("pay")
	if !errors.Is(err, ErrTerminal) {
		t.Fatalf("Fire(\"pay\") from terminal \"shipped\" = %v, want an error wrapping ErrTerminal: terminality outranks the table", err)
	}
	if got := m.State(); got != "shipped" {
		t.Errorf("State() = %q, want \"shipped\": the stale arc must not resurrect a finished machine", got)
	}
	if !m.Done() {
		t.Error("Done() = false, want true")
	}
}

func TestIllegalTransition(t *testing.T) {
	m := order()
	err := m.Fire("ship")
	if err == nil {
		t.Fatal("Fire(\"ship\") from \"new\" = nil, want an error")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("error %v does not wrap ErrInvalidTransition", err)
	}
	if errors.Is(err, ErrTerminal) {
		t.Errorf("error %v wraps ErrTerminal, but \"new\" is not terminal", err)
	}
	if got := m.State(); got != "new" {
		t.Errorf("State() = %q, want \"new\"", got)
	}
}

func TestHistoryRecordsEveryStateOnce(t *testing.T) {
	m := order()
	if err := m.Fire("pay"); err != nil {
		t.Fatal(err)
	}
	if err := m.Fire("ship"); err != nil {
		t.Fatal(err)
	}
	_ = m.Fire("pay") // rejected: terminal

	want := []State{"new", "paid", "shipped"}
	if got := m.History(); !slices.Equal(got, want) {
		t.Errorf("History() = %v, want %v: a rejected event records nothing", got, want)
	}
}

func TestHistoryIsACopy(t *testing.T) {
	m := order()
	h := m.History()
	h[0] = "tampered"
	if got := m.History()[0]; got != "new" {
		t.Errorf("History()[0] = %q after mutating a returned slice, want \"new\"", got)
	}
}

func TestTableIsCopied(t *testing.T) {
	table := map[State]map[Event]State{"new": {"pay": "paid"}}
	m := New("new", table, nil)

	table["new"]["pay"] = "hacked"
	delete(table, "new")

	if err := m.Fire("pay"); err != nil {
		t.Fatalf("Fire(\"pay\") = %v, want nil: the machine must own its table", err)
	}
	if got := m.State(); got != "paid" {
		t.Errorf("State() = %q, want \"paid\"", got)
	}
}

func TestNoTerminalStates(t *testing.T) {
	m := New("a", map[State]map[Event]State{
		"a": {"go": "b"},
		"b": {"go": "a"},
	}, nil)

	for range 4 {
		if err := m.Fire("go"); err != nil {
			t.Fatalf("Fire(\"go\") = %v, want nil", err)
		}
		if m.Done() {
			t.Fatal("Done() = true with no terminal states, want false")
		}
	}
	if got := m.State(); got != "a" {
		t.Errorf("State() = %q, want \"a\"", got)
	}
}

func TestStartingInATerminalState(t *testing.T) {
	m := New("done", map[State]map[Event]State{"done": {"go": "elsewhere"}}, []State{"done"})
	if !m.Done() {
		t.Fatal("Done() = false for a machine built in a terminal state, want true")
	}
	if err := m.Fire("go"); !errors.Is(err, ErrTerminal) {
		t.Errorf("Fire(\"go\") = %v, want an error wrapping ErrTerminal", err)
	}
	if got := m.State(); got != "done" {
		t.Errorf("State() = %q, want \"done\"", got)
	}
}
