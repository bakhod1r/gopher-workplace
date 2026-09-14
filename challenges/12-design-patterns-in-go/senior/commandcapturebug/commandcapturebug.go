// Package commandcapturebug — Gopher Workplace challenge.
package commandcapturebug

import "strings"

// Editor is the document commands act on. The zero Editor is empty.
type Editor struct {
	Text string
}

// Command is a reversible request. Undo reverses exactly one Execute and is only
// called while the document is in the state that Execute left behind.
//
// A command is built at one moment and executed at another — the scheduler queues
// them, the macro recorder stores them, the history replays them. Whatever a
// command needs in order to reverse itself is therefore only knowable when Execute
// runs, not when the command is constructed.
type Command interface {
	Execute()
	Undo()
}

// cmdFunc adapts a pair of closures to Command.
type cmdFunc struct {
	exec func()
	undo func()
}

func (c cmdFunc) Execute() { c.exec() }
func (c cmdFunc) Undo()    { c.undo() }

// NewAppend returns a command that appends s to the document and, on undo, removes
// exactly the bytes it appended.
//
// Examples:
//
//	ed := &Editor{Text: "ab"}
//	c := NewAppend(ed, "cd")
//	c.Execute()   // ed.Text == "abcd"
//	c.Undo()      // ed.Text == "ab"
func NewAppend(ed *Editor, s string) Command {
	return cmdFunc{
		exec: func() { ed.Text += s },
		undo: func() { ed.Text = ed.Text[:len(ed.Text)-len(s)] },
	}
}

// NewUpper returns a command that upper-cases the whole document and, on undo,
// restores the text as it was when Execute ran.
//
// Examples:
//
//	ed := &Editor{Text: "aB!"}
//	c := NewUpper(ed)
//	ed.Text = "zz"
//	c.Execute()   // ed.Text == "ZZ"
//	c.Undo()      // ed.Text == "zz"
func NewUpper(ed *Editor) Command {
	var prev string
	return cmdFunc{
		exec: func() {
			prev = ed.Text
			ed.Text = strings.ToUpper(ed.Text)
		},
		undo: func() { ed.Text = prev },
	}
}

// NewReplace returns a command that replaces the whole document with s and, on
// undo, restores the text the document held at the moment Execute ran.
//
// Building a command must not read the document. The macro recorder builds every
// command in a macro up front and only then runs them one after another, so a
// command that snapshots at construction time restores a document state that two
// or three edits have already moved past.
//
// Examples:
//
//	ed := &Editor{Text: "old"}
//	c := NewReplace(ed, "new")
//	ed.Text = "later"
//	c.Execute()   // ed.Text == "new"
//	c.Undo()      // ed.Text == "later", not "old"
func NewReplace(ed *Editor, s string) Command {
	// CHANGE CODE BELOW THIS LINE
	prev := *ed
	return cmdFunc{
		exec: func() { ed.Text = s },
		undo: func() { *ed = prev },
	}
	// CHANGE CODE ABOVE THIS LINE
}

// History executes commands and reverses them newest first. The zero History is
// ready to use.
type History struct {
	done []Command
}

// Do executes c and remembers it. A nil command is ignored.
func (h *History) Do(c Command) {
	if c == nil {
		return
	}
	c.Execute()
	h.done = append(h.done, c)
}

// Len reports how many commands can still be reversed.
func (h *History) Len() int { return len(h.done) }

// Undo reverses the newest command that has not been reversed and reports whether
// it reversed anything.
func (h *History) Undo() bool {
	if len(h.done) == 0 {
		return false
	}
	last := h.done[len(h.done)-1]
	h.done = h.done[:len(h.done)-1]
	last.Undo()
	return true
}

// UndoAll reverses every remembered command, newest first, and reports how many it
// reversed.
func (h *History) UndoAll() int {
	n := 0
	for h.Undo() {
		n++
	}
	return n
}

// Macro builds every command with build, in order, and only then executes them
// through h. This is how the recorder replays a saved macro: construction of the
// whole batch happens before the first edit is applied.
//
// Examples:
//
//	Macro(&h,
//	    func() Command { return NewAppend(ed, "!") },
//	    func() Command { return NewReplace(ed, "x") },
//	)
func Macro(h *History, build ...func() Command) {
	cmds := make([]Command, 0, len(build))
	for _, b := range build {
		cmds = append(cmds, b())
	}
	for _, c := range cmds {
		h.Do(c)
	}
}
