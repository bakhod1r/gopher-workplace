// Package statestuckbug — Gopher Workplace challenge.
package statestuckbug

import (
	"errors"
	"fmt"
	"maps"
)

// ErrInvalidTransition reports an event the current state does not accept.
var ErrInvalidTransition = errors.New("invalid transition")

// ErrTerminal reports an event fired at a machine that has already finished.
var ErrTerminal = errors.New("terminal state")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Machine is an order lifecycle: a transition table plus a set of terminal
// states. A terminal state is final — reaching it ends the machine's life, and
// no event may move it again, even if the table still lists an arc out of it.
type Machine struct {
	state       State
	transitions map[State]map[Event]State
	terminal    map[State]bool
	history     []State
}

// New returns a machine parked in start, driven by table, whose terminal states
// are the ones named in terminal. Both maps are copied.
func New(start State, table map[State]map[Event]State, terminal []State) *Machine {
	m := &Machine{
		state:       start,
		transitions: make(map[State]map[Event]State, len(table)),
		terminal:    make(map[State]bool, len(terminal)),
		history:     []State{start},
	}
	for from, row := range table {
		m.transitions[from] = maps.Clone(row)
	}
	for _, s := range terminal {
		m.terminal[s] = true
	}
	return m
}

// State reports the state the machine is currently in.
func (m *Machine) State() State { return m.state }

// Done reports whether the machine has reached a terminal state.
func (m *Machine) Done() bool { return m.terminal[m.state] }

// History returns the states the machine has occupied, starting with the state
// it was built in. The caller gets a copy.
func (m *Machine) History() []State { return append([]State(nil), m.history...) }

// Fire applies e.
//
// A machine already in a terminal state accepts nothing: Fire leaves it alone and
// returns an error wrapping ErrTerminal. Otherwise a legal event moves the
// machine, records the new state in the history, and returns nil — including when
// the event moves it *into* a terminal state, which is a normal, successful
// transition. An event the current state does not accept leaves the machine
// alone and returns an error wrapping ErrInvalidTransition.
//
// Examples:
//
//	m := New("new", table, []State{"shipped", "cancelled"})
//	m.Fire("pay")     // nil,  State() == "paid"
//	m.Fire("cancel")  // nil,  State() == "cancelled", Done() == true
//	m.Fire("pay")     // error wrapping ErrTerminal, State() == "cancelled"
func (m *Machine) Fire(e Event) error {
	// CHANGE CODE BELOW THIS LINE
	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}

	m.state = next
	m.history = append(m.history, next)

	if m.terminal[m.state] {
		return fmt.Errorf("%w: %q accepts no events", ErrTerminal, m.state)
	}
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
