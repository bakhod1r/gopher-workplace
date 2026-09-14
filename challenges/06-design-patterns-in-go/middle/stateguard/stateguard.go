// Package stateguard — Gopher Workplace challenge.
package stateguard

import "errors"

// ErrNoTransition reports that the current state has no transition for the event.
var ErrNoTransition = errors.New("no transition")

// ErrGuardRejected reports that transitions existed but every guard said no.
var ErrGuardRejected = errors.New("guard rejected")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Transition is one arc of the machine. A nil Guard means the arc is always
// taken; otherwise the arc is taken only when Guard reports true.
type Transition struct {
	From  State
	Event Event
	To    State
	Guard func() bool
}

// Machine walks a set of guarded transitions and runs entry actions.
type Machine struct {
	state       State
	transitions []Transition
	entry       map[State]func()
}

// New returns a machine parked in start and driven by transitions. The machine
// keeps its own copy of the slice, so appending to the caller's slice afterwards
// must not change the machine.
func New(start State, transitions []Transition) *Machine {
	// TODO(candidate): store start and a copy of transitions.
	panic("not implemented")
}

// OnEntry registers action as the entry action of state s, replacing any action
// already registered for it. Passing a nil action clears it.
func (m *Machine) OnEntry(s State, action func()) {
	// TODO(candidate): record (or clear) the entry action for s.
	panic("not implemented")
}

// State reports the state the machine is currently in.
func (m *Machine) State() State {
	// TODO(candidate): return the current state.
	panic("not implemented")
}

// Fire applies e to the machine.
//
// Candidate arcs are the transitions whose From matches the current state and
// whose Event matches e, considered in the order they were passed to New. The
// first candidate whose guard passes is taken: the machine moves to its To, and
// the entry action of that state runs afterwards — so the action observes
// State() already equal to To. An arc to the state the machine is already in is
// a normal transition and still runs the entry action.
//
// If no arc matches, Fire returns an error wrapping ErrNoTransition. If arcs
// matched but every guard rejected, Fire returns an error wrapping
// ErrGuardRejected. In both cases the state is unchanged and no action runs.
//
// Examples:
//
//	m := New("cart", []Transition{
//		{From: "cart", Event: "checkout", To: "paid", Guard: func() bool { return funded }},
//		{From: "cart", Event: "checkout", To: "declined"},
//	})
//	m.Fire("checkout")  // funded => "paid", otherwise => "declined"
//	m.Fire("refund")    // error wrapping ErrNoTransition
func (m *Machine) Fire(e Event) error {
	// TODO(candidate): pick the first guarded arc that passes, move, run the entry action.
	panic("not implemented")
}
