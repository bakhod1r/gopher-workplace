// Package stateevents — Gopher Workplace challenge.
package stateevents

import "errors"

// ErrInvalidTransition reports an event the current state does not accept.
var ErrInvalidTransition = errors.New("invalid transition")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Change describes a transition that actually happened. Seq numbers the
// transitions of one machine, starting at 1.
type Change struct {
	From  State
	To    State
	Event Event
	Seq   int
}

// Machine is a state machine that reports every transition it performs.
type Machine struct {
	state       State
	transitions map[State]map[Event]State
	seq         int
	listeners   map[int]func(Change)
	nextID      int
}

// New returns a machine parked in start and driven by table, where
// table[from][event] names the state reached. The machine keeps its own copy of
// the table, one level deep.
func New(start State, table map[State]map[Event]State) *Machine {
	// TODO(candidate): store start and a deep copy of table.
	panic("not implemented")
}

// State reports the state the machine is currently in.
func (m *Machine) State() State {
	// TODO(candidate): return the current state.
	panic("not implemented")
}

// Subscribe registers fn to receive every subsequent transition and returns a
// function that cancels the subscription. The cancel function is idempotent:
// calling it twice is not an error, and it may be called from inside a listener.
// A nil fn is ignored and returns a cancel function that does nothing.
func (m *Machine) Subscribe(fn func(Change)) (cancel func()) {
	// TODO(candidate): store fn under a fresh id and return a canceller for it.
	panic("not implemented")
}

// Fire applies e. On a legal transition the machine moves, then notifies every
// listener subscribed when the notification began, in subscription order, with a
// Change carrying the source state, the target state, the event, and the
// machine's transition counter. Listeners observe State() already equal to To.
//
// A self-transition (To equal to the current state) is a real transition and is
// reported like any other. A rejected event moves nothing, notifies nobody, does
// not advance the counter, and returns an error wrapping ErrInvalidTransition.
//
// Examples:
//
//	m := New("idle", map[State]map[Event]State{"idle": {"start": "running"}})
//	m.Subscribe(func(c Change) { fmt.Println(c) })
//	m.Fire("start")  // prints {idle running start 1}
//	m.Fire("start")  // error wrapping ErrInvalidTransition, nothing printed
func (m *Machine) Fire(e Event) error {
	// TODO(candidate): move on a legal event, then notify the listeners.
	panic("not implemented")
}
