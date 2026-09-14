package commandcapturebug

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

func TestUpperCapturesAtExecuteTime(t *testing.T) {
	ed := &Editor{Text: "start"}
	c := NewUpper(ed)
	ed.Text = "middle"
	c.Execute()
	if ed.Text != "MIDDLE" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "MIDDLE")
	}
	c.Undo()
	if ed.Text != "middle" {
		t.Errorf("after Undo, Text = %q, want %q", ed.Text, "middle")
	}
}

func TestReplaceExecuteAndUndo(t *testing.T) {
	ed := &Editor{Text: "old"}
	c := NewReplace(ed, "new")
	c.Execute()
	if ed.Text != "new" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "new")
	}
	c.Undo()
	if ed.Text != "old" {
		t.Errorf("after Undo, Text = %q, want %q", ed.Text, "old")
	}
}

// TestReplaceCapturesAtExecuteTime is the graded test: the state a command
// restores is the state its own Execute found, not the state the constructor saw.
func TestReplaceCapturesAtExecuteTime(t *testing.T) {
	ed := &Editor{Text: "old"}
	c := NewReplace(ed, "new") // built while the document says "old"...
	ed.Text = "later"          // ...the document moves on...
	c.Execute()                // ...and only now does the command run

	if ed.Text != "new" {
		t.Fatalf("after Execute, Text = %q, want %q", ed.Text, "new")
	}
	c.Undo()
	if ed.Text != "later" {
		t.Errorf("after Undo, Text = %q, want %q: undo must restore the document as of Execute, not as of construction (a command that snapshots its receiver when it is built resurrects a state the document already left)",
			ed.Text, "later")
	}
}

func TestReplaceInAMacroDoesNotResurrectOldText(t *testing.T) {
	ed := &Editor{Text: "a"}
	var h History

	// Every command is built first, then all of them run — the recorder's replay.
	Macro(&h,
		func() Command { return NewAppend(ed, "b") },
		func() Command { return NewAppend(ed, "c") },
		func() Command { return NewReplace(ed, "Z") },
	)
	if ed.Text != "Z" {
		t.Fatalf("after the macro, Text = %q, want %q", ed.Text, "Z")
	}

	if !h.Undo() {
		t.Fatal("Undo() = false, want true")
	}
	if ed.Text != "abc" {
		t.Errorf("after undoing the replace, Text = %q, want %q (the replace ran on \"abc\", so that is what it must put back)", ed.Text, "abc")
	}
}

func TestMacroUndoAllRestoresTheDocument(t *testing.T) {
	ed := &Editor{Text: "base"}
	var h History

	Macro(&h,
		func() Command { return NewAppend(ed, "-1") },
		func() Command { return NewReplace(ed, "wiped") },
		func() Command { return NewUpper(ed) },
		func() Command { return NewReplace(ed, "wiped again") },
	)
	if ed.Text != "wiped again" {
		t.Fatalf("after the macro, Text = %q, want %q", ed.Text, "wiped again")
	}

	if got := h.UndoAll(); got != 4 {
		t.Fatalf("UndoAll() = %d, want 4", got)
	}
	if ed.Text != "base" {
		t.Errorf("Text = %q, want %q (undoing a whole macro must restore the original document)", ed.Text, "base")
	}
}

func TestReplaceWithEmptyDocument(t *testing.T) {
	ed := &Editor{}
	c := NewReplace(ed, "x")
	c.Execute()
	c.Undo()
	if ed.Text != "" {
		t.Errorf("Text = %q, want \"\"", ed.Text)
	}
}

func TestReplaceIsReplayable(t *testing.T) {
	ed := &Editor{Text: "one"}
	c := NewReplace(ed, "two")

	c.Execute()
	c.Undo()
	if ed.Text != "one" {
		t.Fatalf("Text = %q, want %q", ed.Text, "one")
	}

	ed.Text = "three"
	c.Execute()
	c.Undo()
	if ed.Text != "three" {
		t.Errorf("Text = %q, want %q (each Execute must record afresh, so the command stays replayable)", ed.Text, "three")
	}
}

func TestTwoReplacesNest(t *testing.T) {
	ed := &Editor{Text: "root"}
	var h History
	h.Do(NewReplace(ed, "one"))
	h.Do(NewReplace(ed, "two"))
	if ed.Text != "two" {
		t.Fatalf("Text = %q, want %q", ed.Text, "two")
	}
	h.Undo()
	if ed.Text != "one" {
		t.Fatalf("Text = %q, want %q", ed.Text, "one")
	}
	h.Undo()
	if ed.Text != "root" {
		t.Errorf("Text = %q, want %q", ed.Text, "root")
	}
}

func TestHistoryBasics(t *testing.T) {
	ed := &Editor{}
	var h History
	h.Do(nil)
	if got := h.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0 (a nil command is not remembered)", got)
	}
	if h.Undo() {
		t.Error("Undo() = true on an empty history, want false")
	}
	h.Do(NewReplace(ed, "x"))
	if got := h.Len(); got != 1 {
		t.Errorf("Len() = %d, want 1", got)
	}
	h.Undo()
	if got := h.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0 (an undone command leaves the stack)", got)
	}
}
