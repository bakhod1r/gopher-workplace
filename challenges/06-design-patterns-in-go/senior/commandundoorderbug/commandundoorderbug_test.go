package commandundoorderbug

import (
	"slices"
	"testing"
)

// recorder is a command that notes when it is executed and when it is reversed,
// so a test can assert the *order* the history walks its stack in.
type recorder struct {
	label string
	log   *[]string
}

func (r recorder) Execute() { *r.log = append(*r.log, "do:"+r.label) }
func (r recorder) Undo()    { *r.log = append(*r.log, "undo:"+r.label) }

func TestAppendExecuteAndUndo(t *testing.T) {
	ed := &Editor{Text: "ab"}
	c := NewAppend(ed, "cd")
	c.Execute()
	if ed.Text != "abcd" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "abcd")
	}
	c.Undo()
	if ed.Text != "ab" {
		t.Errorf("after Undo, Text = %q, want %q", ed.Text, "ab")
	}
}

func TestUpperExecuteAndUndo(t *testing.T) {
	ed := &Editor{Text: "aB!c"}
	c := NewUpper(ed)
	c.Execute()
	if ed.Text != "AB!C" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "AB!C")
	}
	c.Undo()
	if ed.Text != "aB!c" {
		t.Errorf("after Undo, Text = %q, want %q", ed.Text, "aB!c")
	}
}

func TestWrapExecuteAndUndo(t *testing.T) {
	ed := &Editor{Text: "mid"}
	c := NewWrap(ed, "<<", ">")
	c.Execute()
	if ed.Text != "<<mid>" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "<<mid>")
	}
	c.Undo()
	if ed.Text != "mid" {
		t.Errorf("after Undo, Text = %q, want %q", ed.Text, "mid")
	}
}

func TestDoExecutesAndRemembers(t *testing.T) {
	ed := &Editor{}
	var h History
	h.Do(NewAppend(ed, "a"))
	h.Do(nil)
	if ed.Text != "a" {
		t.Errorf("Text = %q, want %q (Do executes the command)", ed.Text, "a")
	}
	if got := h.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1 (a nil command is not remembered)", got)
	}
}

func TestUndoIsLIFO(t *testing.T) {
	ed := &Editor{Text: "base"}
	var h History
	h.Do(NewAppend(ed, "-1"))
	h.Do(NewWrap(ed, "[", "]!"))
	h.Do(NewUpper(ed))
	if ed.Text != "[BASE-1]!" {
		t.Fatalf("Text = %q, want %q", ed.Text, "[BASE-1]!")
	}

	for _, want := range []string{"[base-1]!", "base-1", "base"} {
		if !h.Undo() {
			t.Fatalf("Undo() = false, want true (expected to reach %q)", want)
		}
		if ed.Text != want {
			t.Fatalf("after Undo, Text = %q, want %q", ed.Text, want)
		}
	}
	if h.Undo() {
		t.Error("Undo() = true on a drained history, want false")
	}
}

// TestUndoAllReversesNewestFirst is the graded test: UndoAll must walk the stack
// from the top down, exactly as repeated Undo does.
func TestUndoAllReversesNewestFirst(t *testing.T) {
	var log []string
	a := recorder{"a", &log}
	b := recorder{"b", &log}
	c := recorder{"c", &log}

	var h History
	h.Do(a)
	h.Do(b)
	h.Do(c)

	if got := h.UndoAll(); got != 3 {
		t.Errorf("UndoAll() = %d, want 3", got)
	}

	want := []string{"do:a", "do:b", "do:c", "undo:c", "undo:b", "undo:a"}
	if !slices.Equal(log, want) {
		t.Errorf("command log =\n  %v\nwant\n  %v\n(UndoAll must reverse the newest command first; reversing in insertion order hands each Undo a document state it was never promised)",
			log, want)
	}
}

func TestUndoAllRestoresTheOriginalDocument(t *testing.T) {
	ed := &Editor{Text: "base"}
	var h History
	h.Do(NewAppend(ed, "-1"))
	h.Do(NewWrap(ed, "[", "]!"))
	h.Do(NewUpper(ed))
	if ed.Text != "[BASE-1]!" {
		t.Fatalf("Text = %q, want %q", ed.Text, "[BASE-1]!")
	}

	if got := h.UndoAll(); got != 3 {
		t.Fatalf("UndoAll() = %d, want 3", got)
	}
	if ed.Text != "base" {
		t.Errorf("Text = %q, want %q (undoing everything must restore the document exactly)", ed.Text, "base")
	}
}

func TestUndoAllEmptiesTheHistory(t *testing.T) {
	ed := &Editor{Text: "x"}
	var h History
	h.Do(NewAppend(ed, "y"))
	h.UndoAll()
	if got := h.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
	if got := h.UndoAll(); got != 0 {
		t.Errorf("second UndoAll() = %d, want 0", got)
	}
	if ed.Text != "x" {
		t.Errorf("Text = %q, want %q (a second UndoAll must not reverse anything twice)", ed.Text, "x")
	}
}

func TestUndoAllOnEmptyHistory(t *testing.T) {
	var h History
	if got := h.UndoAll(); got != 0 {
		t.Errorf("UndoAll() = %d, want 0", got)
	}
}

func TestUndoAllMatchesRepeatedUndo(t *testing.T) {
	build := func() (*Editor, *History) {
		ed := &Editor{Text: "seed"}
		h := &History{}
		h.Do(NewAppend(ed, "..."))
		h.Do(NewUpper(ed))
		h.Do(NewWrap(ed, "(", ")"))
		h.Do(NewAppend(ed, "!"))
		return ed, h
	}

	edA, hA := build()
	for hA.Undo() {
	}

	edB, hB := build()
	hB.UndoAll()

	if edA.Text != edB.Text {
		t.Errorf("UndoAll left %q but repeated Undo left %q; the two must be equivalent", edB.Text, edA.Text)
	}
}
