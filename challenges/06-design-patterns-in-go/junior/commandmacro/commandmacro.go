// Package commandmacro — Gopher Workplace challenge.
package commandmacro

// Command is one request packaged as an object.
type Command interface {
	Execute()
}

// CommandFunc adapts a plain function to Command.
type CommandFunc func()

// Execute implements Command.
func (f CommandFunc) Execute() { f() }

// Macro is a Command built from other commands. Because a Macro is itself a
// Command, macros nest: a macro may contain another macro.
type Macro struct {
	cmds []Command
}

// NewMacro records cmds, in order, as a single command. Nil entries are dropped
// at construction time. The returned macro is never nil, so NewMacro() is a
// usable do-nothing command.
//
// Examples:
//
//	NewMacro().Len()                     => 0
//	NewMacro(a, b).Len()                 => 2
//	NewMacro(a, nil, b).Len()            => 2
func NewMacro(cmds ...Command) *Macro {
	// TODO(candidate): store the non-nil commands in order.
	panic("not implemented")
}

// Len reports how many commands this macro holds directly. A nested macro counts
// as one.
func (m *Macro) Len() int {
	// TODO(candidate): report the number of stored commands.
	panic("not implemented")
}

// Add appends more commands to the macro and returns the macro, so calls chain.
// Nil entries are dropped.
//
// Examples:
//
//	NewMacro(a).Add(b, c).Len() => 3
func (m *Macro) Add(cmds ...Command) *Macro {
	// TODO(candidate): append the non-nil commands and return m.
	panic("not implemented")
}

// Execute runs every stored command in order. Running a macro twice runs every
// stored command twice.
//
// Examples:
//
//	m := NewMacro(a, b)
//	m.Execute()   // a, then b
//	m.Execute()   // a, then b again
func (m *Macro) Execute() {
	// TODO(candidate): run each stored command in order.
	panic("not implemented")
}
