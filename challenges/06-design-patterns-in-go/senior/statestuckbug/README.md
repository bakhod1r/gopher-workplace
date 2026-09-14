# The Terminal State That Wasn't

**Level:** senior  
**Topic:** 06-design-patterns-in-go — state

## Context

An order machine has final states — `shipped`, `cancelled` — that end the order's
life. The table it is built from is older than that idea and still carries arcs out
of them, like a `shipped -pay-> paid` row nobody cleaned up. Support has two
complaints in the queue: shipping an order returns an error even though the order
shipped fine, and a cancelled order was seen back in `paid` an hour later.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[statestuckbug.go](statestuckbug.go). Find it and fix it.

Required behaviour of `Fire`:

- moving **into** a terminal state is a normal, successful transition — `nil`, the
  state moves, and the history records it;
- once the machine **is** in a terminal state it accepts nothing: the state is
  unchanged and the error wraps `ErrTerminal`, even when the table still lists an
  arc out of that state;
- an event the current, non-terminal state does not accept leaves the machine alone
  and returns an error wrapping `ErrInvalidTransition`;
- a rejected event appends nothing to the history.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
m.Fire("pay"); m.Fire("ship")     // terminal states: shipped, cancelled

Want: nil, State() == "shipped", Done() == true
Got:  ErrTerminal — a successful move reported as a failure
```

**Example 2:**

```
from "shipped" (terminal), with a stale shipped -pay-> paid arc still in the table
m.Fire("pay")

Want: ErrTerminal, State() == "shipped"
Got:  nil, State() == "paid" — a finished order resurrected
```

**Example 3:**

```
m.Fire("ship") from "new"
Output: error wrapping ErrInvalidTransition, State() == "new"      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern** | Terminality is a property of the machine, not of the table; the two can disagree and the machine must win. |
| 2 | **Precondition vs postcondition** | "May I fire?" is asked of the state you are leaving; asking it of the state you arrived in answers a different question. |
| 3 | **Guard ordering** | A check placed after the mutation cannot prevent the mutation — it can only report on it. |
| 4 | **Absorbing states** | A terminal state has no outgoing arcs by definition, so any arc the table lists out of one is dead data. |
| 5 | **Two sentinels** | `ErrTerminal` and `ErrInvalidTransition` answer "finished" versus "not now"; `errors.Is` keeps both matchable. |
| 6 | **Append-only history** | The history is an audit log, so it must record exactly the moves that actually happened. |

## Hint

The terminal check reads `m.state`. Ask yourself *which* state it is reading — the
one being left, or the one just arrived in — and when that difference matters.

## Validate

```bash
make verify
```
