# The Entry Action That Was Undone

**Level:** senior  
**Topic:** 12-design-patterns-in-go — state

## Context

The order pipeline has pass-through states: `routing` exists only to pick a carrier
and hand the order straight on, which it does by firing the next event from its own
entry action. Since that state was added, orders pile up *in* `routing` and never
reach `shipped` — and the audit trail shows some of them briefly visiting
`broken`, a dead-letter state reachable only from `idle`.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[statereentrybug.go](statereentrybug.go). Find it and fix it.

Required behaviour of `Fire` on a legal event:

- the move is **committed first** — the entry action observes `State()` already
  equal to the state it belongs to;
- `Visited` records the state entered, in the order states were entered;
- an entry action may fire a further event, and the machine ends where *that* event
  put it: the outer `Fire` must not write the state back afterwards;
- a rejected event leaves the machine and the history untouched (already correct,
  outside the markers).

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
idle -start-> routing, routing -done-> shipped, and a stale idle -done-> broken
OnEntry("routing", func() { m.Fire("done") })
m.Fire("start")

Want: State() == "shipped", Visited() == [idle routing shipped]
Got:  State() == "routing", Visited() == [idle routing broken]
```

**Example 2:**

```
OnEntry("routing", func() { seen = m.State() })
m.Fire("start")

Want: seen == "routing"
Got:  seen == "idle"
```

**Example 3:**

```
m.Fire("reset") from "idle"
Output: error wrapping ErrInvalidTransition, State() == "idle"      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern with entry actions** | An entry action belongs to the state it enters, so the state must already be current when it runs. |
| 2 | **Re-entrancy** | `Fire` calls back into user code that calls `Fire`; the outer frame's local variables are stale by the time the action returns. |
| 3 | **Commit ordering** | Publish the new state, then run side effects — the reverse leaves every observer reading the state that was just left. |
| 4 | **Stale locals** | `next` was computed before the action ran; assigning it afterwards silently discards whatever the nested call did. |
| 5 | **Lost update** | Two writes to one field where the second overwrites work it never saw — the same shape as any read-modify-write race, without concurrency. |
| 6 | **Ordering shows up in the log** | `Visited` makes the wrong path visible: the nested event took an arc out of the *previous* state. |

## Hint

Ask when `m.state` stops being the old state. Everything the entry action does — and
everything the outer call does after it returns — hangs on that one line's position.

## Validate

```bash
make verify
```
