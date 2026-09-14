# The Terminal State That Wasn't

## Intuition

There is exactly one terminal check in `Fire`, and it is in the wrong place: it runs
*after* the move. That single misplacement produces two opposite-looking bugs, which
is why the symptom report is confusing.

Read it as a question about `m.state`. Before the assignment, `m.state` is the state
the event is being fired *from* — the state whose terminality decides whether the
event is allowed at all. After the assignment, `m.state` is the state just *arrived
in*, and its terminality says only "the machine has now finished", which is not a
failure.

So the check-after-move rejects the successful move into a terminal state, and — the
serious half — never guards the state you are firing from. A machine sitting in
`shipped` walks straight out of it, provided the table still lists an arc. The stale
`shipped -pay-> paid` row is exactly the kind of leftover that real tables carry, and
the whole point of a terminal set is to make the machine immune to it.

## Approach

1. Ask the terminal question first, of the current state, before anything is read
   from the table.
2. Then do the ordinary lookup and reject an absent arc with `ErrInvalidTransition`.
3. Only then commit: assign the state and append to the history.
4. Return `nil` — even when the state just entered is terminal.

## Solution

```go
func (m *Machine) Fire(e Event) error {
	if m.terminal[m.state] {
		return fmt.Errorf("%w: %q accepts no events", ErrTerminal, m.state)
	}

	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}

	m.state = next
	m.history = append(m.history, next)
	return nil
}
```

Imports are unchanged: `errors`, `fmt`, `maps`.

## Walkthrough

Take the order machine with terminal set `{shipped, cancelled}` and the stale arc.

`Fire("pay")` from `new`: `new` is not terminal, the table gives `paid`, the machine
commits and returns `nil`. `Fire("ship")` from `paid`: `paid` is not terminal either,
the arc gives `shipped`, and the function returns `nil` **after** committing — with
the buggy ordering, this is the point where the check fired and turned a completed
shipment into an error.

`Fire("pay")` from `shipped` is the case that matters. The fixed code asks about
`shipped` before touching the table, finds it terminal, and returns `ErrTerminal`
without reading the stale arc at all. The buggy code read the arc first, assigned
`paid`, appended it to the history, then noticed `paid` is not terminal and returned
`nil` — a resurrected order, with the audit log agreeing that it happened.

`TestStartingInATerminalState` closes the last hole: a machine *built* in a terminal
state never performed a transition, so a post-move check has never run at all and the
first event walks it straight out.

## Pitfalls

- Checking `m.terminal[next]` instead of `m.terminal[m.state]`: same post-hoc
  question, dressed up as a pre-check.
- Returning `ErrTerminal` when the move *enters* a terminal state. Callers treat a
  non-nil error as "nothing happened", and here everything happened.
- Deleting the terminal states' rows from the table in `New` instead of guarding in
  `Fire`. It happens to pass, but a terminal state then reports
  `ErrInvalidTransition`, so the caller can no longer tell "finished" from
  "not right now" — and `New` starts silently rewriting the caller's model.
- Appending to the history before deciding, then trimming on failure. Every extra
  path through an audit log is a chance to leave it wrong.
- Checking terminality but forgetting the machine can be *constructed* in a terminal
  state, so the guard is placed on the success path only.
- Ordering the two rejections the other way — table lookup first, terminal check
  second. A terminal state whose arc is missing then reports
  `ErrInvalidTransition`, and the two sentinels stop being reliable.
- Assuming the table and the terminal set can never disagree. They are two separate
  inputs to `New`, from two different eras of the codebase; the guard exists
  precisely for when they do.
