# Guarded Transitions

**Level:** middle  
**Topic:** 12-design-patterns-in-go — state

## Context

A checkout machine needs more than "this event leads there". Two arcs leave the
cart on the same `checkout` event — one to `paid`, one to `declined` — and which
one is taken depends on a condition evaluated at the moment the event arrives.
Each arriving state also has work to do on entry: send the receipt, start a timer.
That is a transition **guard** plus an **entry action**, and both have to be
strictly ordered so failure never leaves half a move applied.

## Task

Implement the stubs in [stateguard.go](stateguard.go):

1. `New` — park in `start` and take a copy of the transition slice.
2. `OnEntry` — register (or, with a nil action, clear) the entry action of a state.
3. `State` — the current state.
4. `Fire` — consider the transitions whose `From` is the current state and whose
   `Event` matches, **in slice order**; take the first whose `Guard` passes (a nil
   guard always passes), stop evaluating guards there, move, then run the entry
   action of the state just entered.

Ordering and failure rules, all graded:

- the entry action must observe `State()` already equal to the new state;
- a transition to the current state is a normal transition and runs the action;
- no matching arc → an error wrapping `ErrNoTransition`;
- arcs matched but every guard rejected → an error wrapping `ErrGuardRejected`;
- on either error the state is unchanged and **no** action runs.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  arcs: {cart -checkout-> paid, guard: false}, {cart -checkout-> declined}
        m.Fire("checkout")
Output: nil, State() == "declined"
```

_Explanation:_ the first arc's guard rejects, so the next candidate is tried.

**Example 2:**

```
Input:  arcs: {cart -checkout-> paid, guard: false}, {cart -checkout-> declined, guard: false}
        m.Fire("checkout")
Output: error wrapping ErrGuardRejected, State() == "cart"
```

_Explanation:_ the arcs exist, so this is not ErrNoTransition — the caller can tell "impossible" from "not right now".

**Example 3:**

```
Input:  arcs: {a -poke-> a}; OnEntry("a", f); m.Fire("poke") three times
Output: f ran 3 times
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern with guards** | The table alone is no longer deterministic; the guard picks among arcs that share a source and an event. |
| 2 | **Ordered dispatch** | "First match wins" makes an ordered slice, not a map, the right storage — maps have no order. |
| 3 | **Short-circuit evaluation** | Once an arc is taken no further guard may run; guards can have observable cost or side effects. |
| 4 | **Two distinct sentinels** | `ErrNoTransition` and `ErrGuardRejected` answer different questions; `errors.Is` keeps both matchable after wrapping. |
| 5 | **Function values as fields** | A nil `func() bool` field is a legal, meaningful value — "no guard" — as long as you never call it. |
| 6 | **Mutation ordering** | Commit the state *before* running the action, so the action sees a consistent machine and a failure never half-applies. |

## Hint

Two loops are tempting but one suffices: track whether *any* arc matched while you
look for the first arc that passes — that flag is what distinguishes the two errors.

## Validate

```bash
make verify
```
