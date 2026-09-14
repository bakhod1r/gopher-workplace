# The Entry Action That Was Undone

## Intuition

`Fire` runs the entry action **before** assigning `m.state`. That one ordering choice
breaks the machine in two ways at once, and the second is the nasty one.

The obvious half: the action runs while `State()` still reports the state being left.
Any action that inspects the machine reads a lie.

The subtle half is re-entrancy. An entry action is user code, and pass-through states
call `Fire` from it. That nested `Fire` reads `m.state` — still the *old* state — so
it looks up the event in the wrong row: it either fails, or, worse, finds a
same-named arc leaving the old state and takes it. Either way the nested call
finishes and assigns `m.state` itself. Then the outer frame resumes and runs
`m.state = next` with a `next` computed before any of that happened, throwing the
nested transition away.

That is a lost update. There is no concurrency here at all — the interleaving comes
from the call stack — but the shape is identical to a read-modify-write race: two
writes to one location, the second unaware of the first.

## Approach

1. Assign `m.state = next` as the first thing after the arc is resolved.
2. Append the entered state to `visited` — still before any user code runs, so the
   log is ordered by entry.
3. Look up and run the entry action last, with nothing left to do after it returns.

## Solution

```go
func (m *Machine) Fire(e Event) error {
	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}

	m.state = next
	m.visited = append(m.visited, next)
	if action := m.entry[next]; action != nil {
		action()
	}

	return nil
}
```

Imports are unchanged: `errors`, `fmt`, `maps`.

## Walkthrough

The pipeline table is `idle -start-> routing`, `routing -done-> shipped`, and a stale
`idle -done-> broken` left over from an older design. `routing`'s entry action fires
`done`.

Fixed: `Fire("start")` resolves `next = routing`, sets `m.state = "routing"`, logs it,
then runs the action. The nested `Fire("done")` reads `m.state == "routing"`, takes
`routing -done-> shipped`, sets the state and logs it. The action returns, the outer
frame returns `nil`, and nothing else is written. Final state `shipped`, visited
`[idle routing shipped]`.

Buggy: the action runs with `m.state` still `"idle"`. `Fire("done")` therefore reads
the `idle` row, finds the stale `done -> broken` arc, and moves to `broken` — which is
exactly the mystery appearance in the audit trail. It returns; the outer frame then
executes `m.state = next` with `next == "routing"`, so the machine ends parked in
`routing` with `broken` recorded in the history. Every symptom in the ticket, from one
misplaced assignment.

`TestChainOfPassThroughStates` uses distinct event names per hop, so the buggy version
does not loop: the nested `Fire` simply finds no arc out of the stale state and the
chain stops at the first hop.

## Pitfalls

- Running the action first "so it can veto the move". Entry actions have no veto —
  that is what a guard, evaluated before the commit, is for.
- Assigning the state but re-assigning it after the action anyway ("to be sure"),
  which reintroduces the lost update exactly.
- Appending to `visited` after the action instead of before: the nested entry is then
  logged ahead of the state that caused it, and the log no longer reads as a path.
- Snapshotting `m.state` into a local at the top of `Fire` and using it after the
  action. Anything computed before user code runs is stale after it.
- Calling `m.entry[next]` without the nil check, or storing nil actions in the map —
  a nil `func()` panics on call.
- Guarding against re-entrancy with an "in transition" flag that drops the nested
  event. Pass-through states depend on it being delivered.
- Assuming the nested `Fire` "will just fail harmlessly" when the state is stale. A
  table of any age has same-named events on several states, and then it succeeds down
  the wrong arc — silently.
