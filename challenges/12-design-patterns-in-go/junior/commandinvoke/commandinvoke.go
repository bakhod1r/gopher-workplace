// Package commandinvoke — Gopher Workplace challenge.
package commandinvoke

// Light is the receiver a command acts on.
type Light struct {
	On    bool
	Level int
}

// Command is one request, packaged as an object so it can be stored, passed
// around and replayed later.
type Command interface {
	Execute()
}

// TurnOn switches its light on without changing the level.
type TurnOn struct {
	L *Light
}

// Execute switches L on.
func (c TurnOn) Execute() {
	// TODO(candidate): set the light's On field to true.
	panic("not implemented")
}

// TurnOff switches its light off and drops the level to 0.
type TurnOff struct {
	L *Light
}

// Execute switches L off and sets its level to 0.
func (c TurnOff) Execute() {
	// TODO(candidate): set On to false and Level to 0.
	panic("not implemented")
}

// SetLevel sets the brightness and, as a side effect, switches the light on
// when Level is above 0.
type SetLevel struct {
	L     *Light
	Level int
}

// Execute writes Level onto L. A level above 0 also turns the light on; a level
// of 0 turns it off.
func (c SetLevel) Execute() {
	// TODO(candidate): copy Level onto the light and sync the On field.
	panic("not implemented")
}

// Invoker runs commands. It knows nothing about lights — only that a Command
// can be executed. The zero Invoker is ready to use.
type Invoker struct {
	count int
}

// Run executes every command in the order it was passed and reports how many it
// ran. A nil command is skipped and not counted.
//
// Examples:
//
//	var l Light
//	var inv Invoker
//	inv.Run(TurnOn{&l})                    => 1, l == Light{On: true, Level: 0}
//	inv.Run(SetLevel{&l, 40}, TurnOff{&l}) => 2, l == Light{On: false, Level: 0}
//	inv.Run()                              => 0
func (i *Invoker) Run(cmds ...Command) int {
	// TODO(candidate): execute each non-nil command in order, counting them.
	panic("not implemented")
}

// Executed reports how many commands this Invoker has run in total.
//
// Examples:
//
//	var inv Invoker
//	inv.Executed()          => 0
//	inv.Run(TurnOn{&l})
//	inv.Executed()          => 1
func (i *Invoker) Executed() int {
	// TODO(candidate): report the running total.
	panic("not implemented")
}
