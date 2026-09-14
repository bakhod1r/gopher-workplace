# Explicit Transitions

**Level:** junior  
**Topic:** 12-design-patterns-in-go — state

## Context

An order service tracked its lifecycle with a pile of booleans — `paid`,
`shipped`, `cancelled` — and every handler had to guess which combinations were
legal. Impossible orders (cancelled *and* shipped) kept appearing in the
database. The fix is to make the legal moves data: one current state, and a table
saying which event leads where. Anything not in the table is rejected.

## Task

Implement the stubs in [statemachine.go](statemachine.go):

1. `New` — park the machine in `start` and take a copy of `table`, one level deep,
   so a caller mutating their map afterwards cannot change the machine.
2. `State` — the current state.
3. `Can` — whether the current state accepts an event, without moving.
4. `Events` — the events the current state accepts, **sorted**, so the result is
   stable across calls.
5. `Fire` — move on a legal event; on an illegal one leave the state untouched
   and return an error that wraps `ErrInvalidTransition` and names both the
   current state and the event.

A state with no row in the table accepts nothing. A nil table is legal.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  m := New("closed", {closed:{open:opened}, opened:{close:closed}})
        m.Fire("open")
Output: nil, m.State() == "opened"
```

**Example 2:**

```
Input:  m.Fire("close") from state "closed"
Output: error wrapping ErrInvalidTransition, m.State() still "closed"
```

_Explanation:_ a rejected event is a no-op, not a half-applied move.

**Example 3:**

```
Input:  m.Events() from "closed" with row {open:opened, lock:locked}
Output: ["lock", "open"]
```

_Explanation:_ map iteration order is random, so the keys are sorted before returning.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern** | The legal moves are data in a table, not conditionals scattered across handlers. |
| 2 | **Nested maps** | `table[from][event]` — indexing a missing outer key yields a nil map, and indexing *that* is still safe. |
| 3 | **Comma-ok lookup** | `next, ok := m[e]` distinguishes "absent" from "present but the zero value". |
| 4 | **Reference semantics** | A map value is a reference; copying the outer map alone still shares every row. |
| 5 | **Sentinel errors** | `fmt.Errorf("%w: …", ErrInvalidTransition)` adds context and stays matchable with `errors.Is`. |
| 6 | **Deterministic output** | Sorting map keys turns a randomised iteration order into a stable API. |

## Hint

`m.transitions[m.state][e]` is one expression, and it is safe even when the outer
key is missing — the question is only what `ok` tells you.

## Validate

```bash
make verify
```
