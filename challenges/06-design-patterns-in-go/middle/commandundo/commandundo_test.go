package commandundo

import "testing"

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

func TestAppendEmptyString(t *testing.T) {
	ed := &Editor{Text: "ab"}
	c := NewAppend(ed, "")
	c.Execute()
	c.Undo()
	if ed.Text != "ab" {
		t.Errorf("Text = %q, want %q", ed.Text, "ab")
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
		t.Errorf("after Undo, Text = %q, want %q (undo restores the exact previous text)", ed.Text, "aB!c")
	}
}

func TestUpperCapturesStateAtExecuteTime(t *testing.T) {
	ed := &Editor{Text: "start"}
	c := NewUpper(ed)  // built early...
	ed.Text = "middle" // ...the document moved on...
	c.Execute()        // ...and only now does it run
	if ed.Text != "MIDDLE" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "MIDDLE")
	}
	c.Undo()
	if ed.Text != "middle" {
		t.Errorf("after Undo, Text = %q, want %q: undo restores the text as of Execute, not as of construction", ed.Text, "middle")
	}
}

func TestDoExecutes(t *testing.T) {
	ed := &Editor{}
	var h History
	h.Do(NewAppend(ed, "a"))
	if ed.Text != "a" {
		t.Errorf("Text = %q, want %q (Do executes the command)", ed.Text, "a")
	}
	if got := h.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
}

func TestDoIgnoresNil(t *testing.T) {
	var h History
	h.Do(nil)
	if got := h.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0 (a nil command is not remembered)", got)
	}
	if h.Undo() {
		t.Error("Undo() = true on an empty history, want false")
	}
}

func TestUndoIsLIFO(t *testing.T) {
	ed := &Editor{}
	var h History
	h.Do(NewAppend(ed, "a"))
	h.Do(NewAppend(ed, "bb"))
	h.Do(NewAppend(ed, "c"))
	if ed.Text != "abbc" {
		t.Fatalf("Text = %q, want %q", ed.Text, "abbc")
	}

	for _, want := range []string{"abb", "a", ""} {
		if !h.Undo() {
			t.Fatalf("Undo() = false, want true (expected to reach %q)", want)
		}
		if ed.Text != want {
			t.Fatalf("after Undo, Text = %q, want %q (commands undo newest first)", ed.Text, want)
		}
	}
}

func TestUndoOnEmptyHistory(t *testing.T) {
	ed := &Editor{Text: "x"}
	var h History
	if h.Undo() {
		t.Error("Undo() = true on an empty history, want false")
	}
	if ed.Text != "x" {
		t.Errorf("Text = %q, want %q (a failed Undo changes nothing)", ed.Text, "x")
	}
}

func TestUndoPopsSoItIsNotRepeated(t *testing.T) {
	ed := &Editor{}
	var h History
	h.Do(NewAppend(ed, "abc"))
	h.Undo()
	if got := h.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0 (an undone command leaves the stack)", got)
	}
	if h.Undo() {
		t.Error("Undo() = true after the stack was drained, want false")
	}
	if ed.Text != "" {
		t.Errorf("Text = %q, want \"\" (the command must not be undone twice)", ed.Text)
	}
}

func TestMixedCommandsUndoInOrder(t *testing.T) {
	ed := &Editor{Text: "hi"}
	var h History
	h.Do(NewAppend(ed, " there"))
	h.Do(NewUpper(ed))
	if ed.Text != "HI THERE" {
		t.Fatalf("Text = %q, want %q", ed.Text, "HI THERE")
	}
	h.Undo()
	if ed.Text != "hi there" {
		t.Fatalf("after one Undo, Text = %q, want %q", ed.Text, "hi there")
	}
	h.Undo()
	if ed.Text != "hi" {
		t.Errorf("after two Undos, Text = %q, want %q", ed.Text, "hi")
	}
}

func TestUndoAll(t *testing.T) {
	ed := &Editor{Text: "base"}
	var h History
	h.Do(NewAppend(ed, "-1"))
	h.Do(NewUpper(ed))
	h.Do(NewAppend(ed, "-2"))

	if got := h.UndoAll(); got != 3 {
		t.Errorf("UndoAll() = %d, want 3", got)
	}
	if ed.Text != "base" {
		t.Errorf("Text = %q, want %q (undoing everything restores the original document)", ed.Text, "base")
	}
	if got := h.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
	if got := h.UndoAll(); got != 0 {
		t.Errorf("second UndoAll() = %d, want 0", got)
	}
}

func TestRedoingAfterUndoWorks(t *testing.T) {
	ed := &Editor{}
	var h History
	c := NewAppend(ed, "x")
	h.Do(c)
	h.Undo()
	h.Do(c) // the same command value, executed again
	if ed.Text != "x" {
		t.Errorf("Text = %q, want %q (a command must stay replayable)", ed.Text, "x")
	}
	h.Undo()
	if ed.Text != "" {
		t.Errorf("Text = %q, want \"\"", ed.Text)
	}
}
