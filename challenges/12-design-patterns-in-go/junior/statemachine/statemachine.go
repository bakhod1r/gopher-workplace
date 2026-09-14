// Package statemachine — Gopher Workplace challenge.
package statemachine

import "errors"

// ErrInvalidTransition reports an event the current state does not accept.
var ErrInvalidTransition = errors.New("invalid transition")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Machine is a deterministic state machine: from a state, an event either names
// exactly one next state or is rejected.
type Machine struct {
	state       State
	transitions map[State]map[Event]State
}

// New returns a machine parked in start and driven by table, where
// table[from][event] is the state reached by firing event in from.
//
// The machine keeps its own copy of table: mutating the caller's map afterwards
// must not change the machine's behaviour. A nil or empty table is legal — such
// a machine rejects every event.
func New(start State, table map[State]map[Event]State) *Machine {
	// TODO(candidate): store start and a deep copy of table.
	panic("not implemented")
}

// State reports the state the machine is currently in.
func (m *Machine) State() State {
	// TODO(candidate): return the current state.
	panic("not implemented")
}

// Can reports whether firing e from the current state is a legal transition.
func (m *Machine) Can(e Event) bool {
	// TODO(candidate): report whether the current state accepts e.
	panic("not implemented")
}

// Events returns the events the current state accepts, sorted, so the result is
// stable across calls. A state with no outgoing transitions returns an empty
// (possibly nil) slice.
func (m *Machine) Events() []Event {
	// TODO(candidate): collect the keys of the current state's row and sort them.
	panic("not implemented")
}

// Fire applies e. On a legal transition the machine moves to the target state
// and Fire returns nil. On an illegal one the state is left untouched and Fire
// returns an error wrapping ErrInvalidTransition, naming the state and the event.
//
// Examples:
//
//	m := New("idle", map[State]map[Event]State{
//		"idle":    {"start": "running"},
//		"running": {"stop": "idle"},
//	})
//	m.Fire("start")  // nil,  State() == "running"
//	m.Fire("start")  // error wrapping ErrInvalidTransition, State() == "running"
//	m.Fire("stop")   // nil,  State() == "idle"
func (m *Machine) Fire(e Event) error {
	// TODO(candidate): look up the transition, move on success, error otherwise.
	panic("not implemented")
}
