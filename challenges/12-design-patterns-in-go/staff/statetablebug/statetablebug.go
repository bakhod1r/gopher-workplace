// Package statetablebug — Gopher Workplace challenge.
package statetablebug

import (
	"errors"
	"fmt"
	"slices"
)

// ErrInvalidTransition reports an event the current state does not accept.
var ErrInvalidTransition = errors.New("invalid transition")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Transition is one arc of the machine: firing Event in From leads to To.
type Transition struct {
	From  State
	Event Event
	To    State
}

// Machine drives a connection through a protocol state machine. It is
// constructed once and then fired at on every packet, so a successful Fire sits
// on the hot path: it must not allocate, and its cost must not grow with the
// size of the transition table.
type Machine struct {
	state State
	arcs  []Transition
	index map[State]map[Event]State
}

// New returns a machine parked in start and driven by arcs. The machine keeps its
// own copy of the slice. When two arcs share a From and an Event, the first one
// wins.
func New(start State, arcs []Transition) *Machine {
	m := &Machine{
		state: start,
		arcs:  slices.Clone(arcs),
		index: make(map[State]map[Event]State),
	}
	for _, t := range m.arcs {
		row, ok := m.index[t.From]
		if !ok {
			row = make(map[Event]State)
			m.index[t.From] = row
		}
		if _, dup := row[t.Event]; !dup {
			row[t.Event] = t.To
		}
	}
	return m
}

// State reports the state the machine is currently in.
func (m *Machine) State() State { return m.state }

// Fire applies e: on a legal event the machine moves and Fire returns nil, on an
// illegal one the machine is untouched and Fire returns an error wrapping
// ErrInvalidTransition.
//
// A successful Fire performs zero allocations, whatever the size of the table.
//
// Examples:
//
//	m := New("idle", []Transition{{"idle", "open", "ready"}, {"ready", "close", "idle"}})
//	m.Fire("open")   // nil, State() == "ready"
//	m.Fire("open")   // error wrapping ErrInvalidTransition, State() == "ready"
func (m *Machine) Fire(e Event) error {
	// CHANGE CODE BELOW THIS LINE
	row := make(map[Event]State, len(m.arcs))
	for _, t := range m.arcs {
		if t.From != m.state {
			continue
		}
		if _, dup := row[t.Event]; !dup {
			row[t.Event] = t.To
		}
	}

	next, ok := row[e]
	// CHANGE CODE ABOVE THIS LINE

	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}
	m.state = next
	return nil
}
