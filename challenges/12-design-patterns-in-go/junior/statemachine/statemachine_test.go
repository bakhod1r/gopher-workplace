package statemachine

import (
	"errors"
	"strings"
	"testing"
)

func door() *Machine {
	return New("closed", map[State]map[Event]State{
		"closed": {"open": "opened", "lock": "locked"},
		"opened": {"close": "closed"},
		"locked": {"unlock": "closed"},
	})
}

func TestStartState(t *testing.T) {
	if got := door().State(); got != "closed" {
		t.Errorf("State() = %q, want \"closed\"", got)
	}
}

func TestFireLegalTransition(t *testing.T) {
	m := door()
	if err := m.Fire("open"); err != nil {
		t.Fatalf("Fire(\"open\") = %v, want nil", err)
	}
	if got := m.State(); got != "opened" {
		t.Errorf("State() = %q, want \"opened\"", got)
	}
}

func TestFireSequence(t *testing.T) {
	m := door()
	for _, e := range []Event{"open", "close", "lock", "unlock"} {
		if err := m.Fire(e); err != nil {
			t.Fatalf("Fire(%q) = %v, want nil", e, err)
		}
	}
	if got := m.State(); got != "closed" {
		t.Errorf("State() = %q, want \"closed\"", got)
	}
}

func TestFireIllegalTransition(t *testing.T) {
	m := door()
	err := m.Fire("close")
	if err == nil {
		t.Fatal("Fire(\"close\") from \"closed\" = nil, want an error")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("error %v does not wrap ErrInvalidTransition", err)
	}
	if got := m.State(); got != "closed" {
		t.Errorf("State() = %q after a rejected event, want \"closed\": a rejected event must not move the machine", got)
	}
}

func TestErrorMentionsStateAndEvent(t *testing.T) {
	m := door()
	err := m.Fire("close")
	if err == nil {
		t.Fatal("want an error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "closed") || !strings.Contains(msg, "close") {
		t.Errorf("error %q should name the state and the event", msg)
	}
}

func TestUnknownState(t *testing.T) {
	m := New("nowhere", map[State]map[Event]State{"closed": {"open": "opened"}})
	if m.Can("open") {
		t.Error("Can(\"open\") = true from a state with no row, want false")
	}
	if err := m.Fire("open"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("Fire from a state with no row = %v, want ErrInvalidTransition", err)
	}
}

func TestEmptyTable(t *testing.T) {
	m := New("idle", nil)
	if m.Can("go") {
		t.Error("Can on an empty table = true, want false")
	}
	if got := len(m.Events()); got != 0 {
		t.Errorf("Events() length = %d, want 0", got)
	}
}

func TestCan(t *testing.T) {
	m := door()
	if !m.Can("open") {
		t.Error("Can(\"open\") = false, want true")
	}
	if m.Can("close") {
		t.Error("Can(\"close\") = true from \"closed\", want false")
	}
	if got := m.State(); got != "closed" {
		t.Errorf("Can moved the machine to %q; it must not", got)
	}
}

func TestEventsSorted(t *testing.T) {
	m := door()
	got := m.Events()
	want := []Event{"lock", "open"}
	if len(got) != len(want) {
		t.Fatalf("Events() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Events() = %v, want %v", got, want)
		}
	}
}

func TestTableIsCopied(t *testing.T) {
	table := map[State]map[Event]State{"closed": {"open": "opened"}}
	m := New("closed", table)

	table["closed"]["open"] = "hacked"
	delete(table, "closed")

	if err := m.Fire("open"); err != nil {
		t.Fatalf("Fire(\"open\") = %v, want nil: the machine must own its table", err)
	}
	if got := m.State(); got != "opened" {
		t.Errorf("State() = %q, want \"opened\": mutating the caller's map changed the machine", got)
	}
}

func TestMachinesAreIndependent(t *testing.T) {
	a, b := door(), door()
	if err := a.Fire("open"); err != nil {
		t.Fatal(err)
	}
	if got := b.State(); got != "closed" {
		t.Errorf("second machine State() = %q, want \"closed\"", got)
	}
}
