package commandredo

import "testing"

func TestAddExecuteAndUndo(t *testing.T) {
	ctr := &Counter{Value: 2}
	c := NewAdd(ctr, 5)
	c.Execute()
	if ctr.Value != 7 {
		t.Fatalf("after Execute, Value = %d, want 7", ctr.Value)
	}
	c.Undo()
	if ctr.Value != 2 {
		t.Errorf("after Undo, Value = %d, want 2", ctr.Value)
	}
}

func TestSetRestoresWhatItOverwrote(t *testing.T) {
	ctr := &Counter{Value: 3}
	c := NewSet(ctr, 9)
	c.Execute()
	if ctr.Value != 9 {
		t.Fatalf("after Execute, Value = %d, want 9", ctr.Value)
	}
	c.Undo()
	if ctr.Value != 3 {
		t.Errorf("after Undo, Value = %d, want 3", ctr.Value)
	}
}

func TestSetCapturesAtExecuteTime(t *testing.T) {
	ctr := &Counter{Value: 3}
	c := NewSet(ctr, 9)
	ctr.Value = 40 // the counter moved on before the command ran
	c.Execute()
	c.Undo()
	if ctr.Value != 40 {
		t.Errorf("after Undo, Value = %d, want 40: Set restores the value as of Execute", ctr.Value)
	}
}

func TestFreshHistory(t *testing.T) {
	var h History
	if h.CanUndo() || h.CanRedo() {
		t.Errorf("CanUndo/CanRedo = %v/%v on a fresh history, want false/false", h.CanUndo(), h.CanRedo())
	}
	if h.Undo() {
		t.Error("Undo() = true on a fresh history, want false")
	}
	if h.Redo() {
		t.Error("Redo() = true on a fresh history, want false")
	}
}

func TestUndoThenRedo(t *testing.T) {
	ctr := &Counter{}
	var h History
	h.Do(NewAdd(ctr, 5))
	if ctr.Value != 5 {
		t.Fatalf("Value = %d, want 5", ctr.Value)
	}

	if !h.Undo() {
		t.Fatal("Undo() = false, want true")
	}
	if ctr.Value != 0 {
		t.Fatalf("after Undo, Value = %d, want 0", ctr.Value)
	}
	if !h.CanRedo() {
		t.Fatal("CanRedo() = false after an Undo, want true")
	}

	if !h.Redo() {
		t.Fatal("Redo() = false, want true")
	}
	if ctr.Value != 5 {
		t.Errorf("after Redo, Value = %d, want 5", ctr.Value)
	}
	if h.Redo() {
		t.Error("second Redo() = true, want false (the redo stack is empty)")
	}
}

func TestRedoOrderIsLIFO(t *testing.T) {
	ctr := &Counter{}
	var h History
	h.Do(NewAdd(ctr, 1))
	h.Do(NewSet(ctr, 100))
	h.Do(NewAdd(ctr, 5))
	if ctr.Value != 105 {
		t.Fatalf("Value = %d, want 105", ctr.Value)
	}

	h.Undo()
	h.Undo()
	h.Undo()
	if ctr.Value != 0 {
		t.Fatalf("after undoing everything, Value = %d, want 0", ctr.Value)
	}

	for _, want := range []int{1, 100, 105} {
		if !h.Redo() {
			t.Fatalf("Redo() = false, want true (expected to reach %d)", want)
		}
		if ctr.Value != want {
			t.Fatalf("after Redo, Value = %d, want %d (redo replays in the original order)", ctr.Value, want)
		}
	}
	if h.Redo() {
		t.Error("Redo() = true after replaying everything, want false")
	}
}

func TestDoClearsTheRedoStack(t *testing.T) {
	ctr := &Counter{}
	var h History
	h.Do(NewAdd(ctr, 1))
	h.Do(NewAdd(ctr, 2))
	h.Undo()
	h.Undo()
	if !h.CanRedo() {
		t.Fatal("CanRedo() = false after two Undos, want true")
	}

	h.Do(NewAdd(ctr, 10))
	if h.CanRedo() {
		t.Error("CanRedo() = true after a new command, want false: a fresh command discards the redo branch")
	}
	if h.Redo() {
		t.Error("Redo() = true after a new command, want false")
	}
	if ctr.Value != 10 {
		t.Errorf("Value = %d, want 10 (nothing from the discarded branch may re-run)", ctr.Value)
	}
}

func TestPartialUndoThenDo(t *testing.T) {
	ctr := &Counter{}
	var h History
	h.Do(NewAdd(ctr, 1))
	h.Do(NewAdd(ctr, 2))
	h.Do(NewAdd(ctr, 4))
	h.Undo() // drops the +4
	if ctr.Value != 3 {
		t.Fatalf("Value = %d, want 3", ctr.Value)
	}

	h.Do(NewAdd(ctr, 8))
	if ctr.Value != 11 {
		t.Fatalf("Value = %d, want 11", ctr.Value)
	}
	if h.CanRedo() {
		t.Error("CanRedo() = true, want false")
	}

	// The surviving timeline is +1, +2, +8.
	for _, want := range []int{3, 1, 0} {
		if !h.Undo() {
			t.Fatalf("Undo() = false, want true (expected to reach %d)", want)
		}
		if ctr.Value != want {
			t.Fatalf("after Undo, Value = %d, want %d", ctr.Value, want)
		}
	}
	if h.Undo() {
		t.Error("Undo() = true on a drained history, want false")
	}
}

func TestDoIgnoresNil(t *testing.T) {
	ctr := &Counter{}
	var h History
	h.Do(NewAdd(ctr, 1))
	h.Undo()
	h.Do(nil)
	if !h.CanRedo() {
		t.Error("CanRedo() = false after Do(nil), want true: a nil command is ignored entirely")
	}
	if h.CanUndo() {
		t.Error("CanUndo() = true after Do(nil), want false")
	}
}

func TestRedoThenUndoAgain(t *testing.T) {
	ctr := &Counter{Value: 7}
	var h History
	h.Do(NewSet(ctr, 20))
	h.Undo()
	h.Redo()
	if ctr.Value != 20 {
		t.Fatalf("after Redo, Value = %d, want 20", ctr.Value)
	}
	if !h.Undo() {
		t.Fatal("Undo() = false after a Redo, want true")
	}
	if ctr.Value != 7 {
		t.Errorf("Value = %d, want 7 (a redone command is undoable again)", ctr.Value)
	}
}
