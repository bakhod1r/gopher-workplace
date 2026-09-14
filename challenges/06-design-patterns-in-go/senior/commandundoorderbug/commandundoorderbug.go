// Package commandundoorderbug — Gopher Workplace challenge.
package commandundoorderbug

import "strings"

// Editor is the document commands act on. The zero Editor is empty.
type Editor struct {
	Text string
}

// Command is a reversible request. Undo reverses exactly one Execute and is only
// called while the document is in the state that Execute left behind.
type Command interface {
	Execute()
	Undo()
}

type appendCmd struct {
	ed *Editor
	s  string
}

func (c *appendCmd) Execute() { c.ed.Text += c.s }
func (c *appendCmd) Undo()    { c.ed.Text = c.ed.Text[:len(c.ed.Text)-len(c.s)] }

// NewAppend returns a command that appends s and, on undo, removes exactly the
// bytes it appended.
func NewAppend(ed *Editor, s string) Command { return &appendCmd{ed: ed, s: s} }

type upperCmd struct {
	ed   *Editor
	prev string
}

func (c *upperCmd) Execute() {
	c.prev = c.ed.Text
	c.ed.Text = strings.ToUpper(c.ed.Text)
}

func (c *upperCmd) Undo() { c.ed.Text = c.prev }

// NewUpper returns a command that upper-cases the document and, on undo, restores
// the text as it was when Execute ran.
func NewUpper(ed *Editor) Command { return &upperCmd{ed: ed} }

type wrapCmd struct {
	ed     *Editor
	prefix string
	suffix string
}

func (c *wrapCmd) Execute() { c.ed.Text = c.prefix + c.ed.Text + c.suffix }
func (c *wrapCmd) Undo() {
	c.ed.Text = c.ed.Text[len(c.prefix) : len(c.ed.Text)-len(c.suffix)]
}

// NewWrap returns a command that surrounds the whole document with prefix and
// suffix, and strips them again on undo.
func NewWrap(ed *Editor, prefix, suffix string) Command {
	return &wrapCmd{ed: ed, prefix: prefix, suffix: suffix}
}

// History records executed commands so they can be reversed. The zero History is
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

// UndoAll reverses every remembered command and reports how many it reversed. The
// history is empty afterwards.
//
// Each command's Undo assumes the document is exactly as its own Execute left it,
// so the commands must be reversed newest first — peeling the edits back off in
// the reverse of the order they were applied.
//
// Examples:
//
//	h.Do(a); h.Do(b); h.Do(c)
//	h.UndoAll() => 3   // c is reversed, then b, then a
func (h *History) UndoAll() int {
	// CHANGE CODE BELOW THIS LINE
	n := 0
	for _, c := range h.done {
		c.Undo()
		n++
	}
	h.done = h.done[:0]
	return n
	// CHANGE CODE ABOVE THIS LINE
}
