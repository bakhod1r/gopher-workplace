package commandmacro

import (
	"slices"
	"testing"
)

// recorder builds commands that append their label to a shared log.
type recorder struct{ log []string }

func (r *recorder) cmd(label string) Command {
	return CommandFunc(func() { r.log = append(r.log, label) })
}

func TestEmptyMacroIsANoOp(t *testing.T) {
	m := NewMacro()
	if m == nil {
		t.Fatal("NewMacro() returned nil, want a usable empty macro")
	}
	if got := m.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
	m.Execute() // must not panic
}

func TestMacroExecutesInOrder(t *testing.T) {
	var r recorder
	m := NewMacro(r.cmd("a"), r.cmd("b"), r.cmd("c"))
	m.Execute()
	if want := []string{"a", "b", "c"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
}

func TestNewMacroDropsNil(t *testing.T) {
	var r recorder
	m := NewMacro(nil, r.cmd("a"), nil, r.cmd("b"))
	if got := m.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2 (nil commands are dropped)", got)
	}
	m.Execute()
	if want := []string{"a", "b"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
}

func TestAddAppendsAndChains(t *testing.T) {
	var r recorder
	m := NewMacro(r.cmd("a")).Add(r.cmd("b"), nil).Add(r.cmd("c"))
	if got := m.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
	m.Execute()
	if want := []string{"a", "b", "c"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
}

func TestMacroIsRepeatable(t *testing.T) {
	var r recorder
	m := NewMacro(r.cmd("a"), r.cmd("b"))
	m.Execute()
	m.Execute()
	if want := []string{"a", "b", "a", "b"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v (a macro is replayable)", r.log, want)
	}
}

func TestMacrosNest(t *testing.T) {
	var r recorder
	inner := NewMacro(r.cmd("b"), r.cmd("c"))
	outer := NewMacro(r.cmd("a"), inner, r.cmd("d"))

	if got := outer.Len(); got != 3 {
		t.Errorf("outer.Len() = %d, want 3 (a nested macro counts as one command)", got)
	}
	outer.Execute()
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
}

func TestMacroSatisfiesCommand(t *testing.T) {
	var r recorder
	var c Command = NewMacro(r.cmd("a"))
	c.Execute()
	if want := []string{"a"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
}

func TestAddAfterExecute(t *testing.T) {
	var r recorder
	m := NewMacro(r.cmd("a"))
	m.Execute()
	m.Add(r.cmd("b"))
	m.Execute()
	if want := []string{"a", "a", "b"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
}
