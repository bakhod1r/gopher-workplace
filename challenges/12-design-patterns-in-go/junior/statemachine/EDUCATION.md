# Explicit Transitions

## Intuition

A state machine replaces "which flags are set" with "where am I". The set of legal
moves stops being knowledge spread over handlers and becomes one table the machine
owns. Two consequences follow immediately: an illegal move is detectable (it is
simply absent from the table), and it is *cheap* to reject, because rejecting means
doing nothing at all.

Owning the table matters as much as reading it. If the machine keeps the caller's
map, the caller can rewrite the rules after construction — the machine's guarantee
would be worth nothing.

## Approach

1. In `New`, allocate a fresh outer map and clone each row into it.
2. `State` returns the field.
3. `Can` does a comma-ok lookup on `m.transitions[m.state]` and returns `ok`.
4. `Events` collects that row's keys and sorts them.
5. `Fire` does the same lookup; on `!ok` return a wrapped `ErrInvalidTransition`
   *before* touching the state, otherwise assign the target.

## Solution

```go
func New(start State, table map[State]map[Event]State) *Machine {
	m := &Machine{state: start, transitions: make(map[State]map[Event]State, len(table))}
	for from, row := range table {
		m.transitions[from] = maps.Clone(row)
	}
	return m
}

func (m *Machine) State() State { return m.state }

func (m *Machine) Can(e Event) bool {
	_, ok := m.transitions[m.state][e]
	return ok
}

func (m *Machine) Events() []Event {
	events := slices.Collect(maps.Keys(m.transitions[m.state]))
	slices.Sort(events)
	return events
}

func (m *Machine) Fire(e Event) error {
	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}
	m.state = next
	return nil
}
```

Imports: `errors`, `fmt`, `maps`, `slices`.

## Walkthrough

`New("closed", {closed:{open:opened, lock:locked}, opened:{close:closed}})` builds a
new outer map with two cloned rows. `Fire("open")` indexes `transitions["closed"]`,
finds `open → opened`, sets `state = "opened"`.

`Fire("open")` again now indexes `transitions["opened"]`, whose row holds only
`close`. `ok` is false, so the function returns before the assignment and the state
stays `"opened"` — which is exactly what `TestFireIllegalTransition` checks.

If the start state were `"nowhere"`, `transitions["nowhere"]` is a nil map. Indexing
a nil map is legal in Go and yields the zero value with `ok == false`, so the same
code path rejects the event without a nil check.

## Pitfalls

- Storing `table` directly. `TestTableIsCopied` mutates the caller's map afterwards;
  the machine must be immune.
- Copying only the outer map (`maps.Clone(table)`). Every row is still the caller's
  map, so `table["closed"]["open"] = "hacked"` is visible to the machine.
- Assigning `m.state = next` before checking `ok` — the machine then walks into the
  zero state `""` on every rejected event.
- Returning a bare `ErrInvalidTransition`: the test wants context in the message, and
  a bare sentinel forces the caller to reconstruct which event failed.
- Returning `errors.New(...)` instead of wrapping with `%w`, which breaks `errors.Is`.
- Returning `Events()` in map order. It compiles, passes once, and fails on a rerun —
  Go deliberately randomises map iteration.
- Guarding with `if _, ok := m.transitions[m.state]; !ok` before the inner lookup;
  harmless, but unnecessary — the nil-map read already does the right thing.
