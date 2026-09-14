# Guarded Transitions

## Intuition

A plain transition table is a function: `(state, event) → state`. Add guards and it
becomes a *relation* — several arcs can leave the same state on the same event — and
something has to resolve the ambiguity. Resolving it by slice order is the standard
answer: the arcs read top-to-bottom like a `switch`, most specific first, with an
unguarded arc at the bottom acting as the default case.

The second idea is transactional ordering. A `Fire` either commits fully (state
moved, entry action run) or does nothing at all. That forces a specific sequence:
decide first, then assign the state, then run the action. Running the action before
assigning would show it a stale machine; assigning before deciding would leave a
rejected event visible in `State()`.

## Approach

1. Walk the copied transitions in order.
2. Skip arcs whose `From` or `Event` do not match; remember with a flag that a
   matching arc was seen.
3. For a matching arc, call `Guard` unless it is nil, and skip on false.
4. On the first arc that passes: assign `m.state = t.To`, then look up and call the
   entry action if one is registered, then return nil.
5. After the loop, return `ErrGuardRejected` if the flag was set, `ErrNoTransition`
   otherwise.

## Solution

```go
func New(start State, transitions []Transition) *Machine {
	return &Machine{
		state:       start,
		transitions: slices.Clone(transitions),
		entry:       make(map[State]func()),
	}
}

func (m *Machine) OnEntry(s State, action func()) {
	if action == nil {
		delete(m.entry, s)
		return
	}
	m.entry[s] = action
}

func (m *Machine) State() State { return m.state }

func (m *Machine) Fire(e Event) error {
	matched := false
	for _, t := range m.transitions {
		if t.From != m.state || t.Event != e {
			continue
		}
		matched = true
		if t.Guard != nil && !t.Guard() {
			continue
		}
		m.state = t.To
		if action := m.entry[t.To]; action != nil {
			action()
		}
		return nil
	}
	if matched {
		return fmt.Errorf("%w: state %q, event %q", ErrGuardRejected, m.state, e)
	}
	return fmt.Errorf("%w: state %q, event %q", ErrNoTransition, m.state, e)
}
```

Imports: `errors`, `fmt`, `slices`.

## Walkthrough

Take the checkout arcs `{cart -checkout-> paid, guard}` and `{cart -checkout-> declined}`
with `funded == false`.

`Fire("checkout")` reads the first arc: `From` and `Event` match, so `matched` is set.
The guard runs and returns false, so the loop continues *without* touching the state.
The second arc matches too; its guard is nil, so it is taken. `m.state` becomes
`"declined"`, and the entry action for `declined` — if any — runs while `State()`
already reports `"declined"`.

Now set both guards to false. Both arcs match and both reject, the loop ends, and
because `matched` is true the caller gets `ErrGuardRejected` rather than
`ErrNoTransition`. `m.state` was never assigned, so `State()` is still `"cart"`, and
`fmt.Errorf` reports that original state in the message.

## Pitfalls

- Storing the transitions in a `map[State]map[Event]Transition`. It loses the order
  that decides which guard wins, and it silently drops all but one arc per pair.
- Calling `t.Guard()` without the nil check — a nil func value panics on call, and
  "no guard" is the common case.
- Returning `ErrNoTransition` when guards rejected. The caller cannot then tell a
  misconfigured machine from a temporarily-blocked one.
- Running the entry action before `m.state = t.To`; `TestEntryActionRunsAfterTheMove`
  catches it, and any action that inspects the machine would read a stale state.
- Treating `To == m.state` as "nothing happened" and skipping the entry action — a
  self-transition is a real transition.
- Keeping the caller's slice instead of `slices.Clone`; a later append or element
  write reaches into the machine.
- Evaluating every guard up front to "collect the candidates". Guards may be
  expensive or observable, and the contract stops at the first one that passes.
- Using `if _, ok := m.entry[t.To]; ok` but storing nil actions anyway, so `OnEntry(s, nil)`
  leaves a nil entry behind that later panics — delete the key instead.
