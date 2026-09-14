// Package statereentrybug — Gopher Workplace challenge.
package statereentrybug

import (
	"errors"
	"fmt"
	"maps"
)

// ErrInvalidTransition reports an event the current state does not accept.
var ErrInvalidTransition = errors.New("invalid transition")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Machine is a state machine whose states may have entry actions.
//
// An entry action is allowed to drive the machine further: a state that exists
// only to be passed through fires the next event from its own entry action, so
// Fire is re-entrant through the actions it runs.
type Machine struct {
	state       State
	transitions map[State]map[Event]State
	entry       map[State]func()
	visited     []State
}

// New returns a machine parked in start and driven by table. The machine keeps
// its own copy of table, one level deep.
func New(start State, table map[State]map[Event]State) *Machine {
	m := &Machine{
		state:       start,
		transitions: make(map[State]map[Event]State, len(table)),
		entry:       make(map[State]func()),
		visited:     []State{start},
	}
	for from, row := range table {
		m.transitions[from] = maps.Clone(row)
	}
	return m
}

// OnEntry registers action as the entry action of state s, replacing any action
// already registered for it. A nil action clears it.
func (m *Machine) OnEntry(s State, action func()) {
	if action == nil {
		delete(m.entry, s)
		return
	}
	m.entry[s] = action
}

// State reports the state the machine is currently in.
func (m *Machine) State() State { return m.state }

// Visited returns the states the machine has occupied, starting with the state it
// was built in. The caller gets a copy.
func (m *Machine) Visited() []State { return append([]State(nil), m.visited...) }

// Fire applies e.
//
// An event the current state does not accept leaves the machine alone and returns
// an error wrapping ErrInvalidTransition. Otherwise the machine commits the move —
// the new state is current and recorded in Visited — and only then runs the entry
// action of the state it just entered.
//
// The action therefore observes State() already equal to the state it belongs to,
// and an action that fires a further event leaves the machine where *that* event
// put it: the outer Fire must not undo the work its action did.
//
// Examples:
//
//	m := New("idle", table)
//	m.OnEntry("routing", func() { m.Fire("done") })
//	m.Fire("start")  // nil, State() == "shipped", Visited() == [idle routing shipped]
func (m *Machine) Fire(e Event) error {
	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}

	// CHANGE CODE BELOW THIS LINE
	m.visited = append(m.visited, next)
	if action := m.entry[next]; action != nil {
		action()
	}
	m.state = next
	// CHANGE CODE ABOVE THIS LINE

	return nil
}
