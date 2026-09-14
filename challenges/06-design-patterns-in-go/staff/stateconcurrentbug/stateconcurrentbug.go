// Package stateconcurrentbug — Gopher Workplace challenge.
package stateconcurrentbug

import (
	"errors"
	"fmt"
	"maps"
	"sync"
)

// ErrInvalidTransition reports an event the current state does not accept.
var ErrInvalidTransition = errors.New("invalid transition")

// State names one state of the machine.
type State string

// Event names one input the machine reacts to.
type Event string

// Machine is a state machine shared by many goroutines: request handlers fire
// events into it while a metrics goroutine polls State and Transitions.
//
// Every exported method must be safe to call concurrently, and a successful Fire
// must be atomic — the lookup, the move and the counter increment are one step,
// so no two goroutines can decide their next state from the same current state.
type Machine struct {
	mu          sync.Mutex
	state       State
	transitions map[State]map[Event]State
	moves       int
}

// New returns a machine parked in start and driven by table. The machine keeps
// its own copy of table, one level deep.
func New(start State, table map[State]map[Event]State) *Machine {
	m := &Machine{
		state:       start,
		transitions: make(map[State]map[Event]State, len(table)),
	}
	for from, row := range table {
		m.transitions[from] = maps.Clone(row)
	}
	return m
}

// State reports the state the machine is currently in.
func (m *Machine) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// Transitions reports how many events have moved the machine so far. Rejected
// events do not count.
func (m *Machine) Transitions() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moves
}

// Fire applies e.
//
// On a legal event the machine moves and the transition counter is incremented;
// on an illegal one the machine is untouched and Fire returns an error wrapping
// ErrInvalidTransition. Fire may be called from any number of goroutines at once,
// concurrently with State and Transitions.
//
// Examples:
//
//	m := New("a", map[State]map[Event]State{"a": {"go": "b"}, "b": {"go": "a"}})
//	m.Fire("go")        // nil, State() == "b", Transitions() == 1
//	go m.Fire("go")     // safe: N successful fires leave Transitions() == N
func (m *Machine) Fire(e Event) error {
	// CHANGE CODE BELOW THIS LINE
	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}

	m.state = next
	m.moves++
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
