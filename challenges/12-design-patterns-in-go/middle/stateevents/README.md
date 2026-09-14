# Transitions as Events

**Level:** middle  
**Topic:** 12-design-patterns-in-go — state

## Context

Auditing, metrics and cache invalidation all want to know when an entity's state
changed — and none of them belong inside the machine. So the machine reports:
every transition it performs is published as a `Change` carrying where it came
from, where it went, what caused it, and a sequence number that makes the stream
orderable and gap-free. Listeners attach and detach at runtime, including from
inside a notification.

## Task

Implement the stubs in [stateevents.go](stateevents.go):

1. `New` — park in `start`, take a copy of the table one level deep.
2. `State` — the current state.
3. `Subscribe` — register a listener and return an **idempotent** cancel
   function; a nil listener is ignored but still returns a usable cancel.
4. `Fire` — on a legal event move the machine, bump the transition counter, and
   notify listeners **in subscription order** with the resulting `Change`.

Graded rules:

- listeners observe `State()` already equal to `Change.To`;
- `Seq` starts at 1 and counts only transitions that happened;
- a self-transition is a real transition and is reported;
- a rejected event moves nothing, notifies nobody, does not advance `Seq`, and
  returns an error wrapping `ErrInvalidTransition`;
- the listener set is fixed when a notification starts: subscribing during one
  waits for the next transition, cancelling during one takes effect from the next.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  m := New("idle", {idle:{start:running}, running:{stop:idle}})
        m.Subscribe(rec); m.Fire("start"); m.Fire("stop")
Output: {From:idle To:running Event:start Seq:1}, {From:running To:idle Event:stop Seq:2}
```

**Example 2:**

```
Input:  m.Fire("stop") from "idle"
Output: error wrapping ErrInvalidTransition; no Change published, Seq unchanged
```

**Example 3:**

```
Input:  a's listener cancels b, then m.Fire("start"), then m.Fire("stop")
Output: first transition notifies a and b; second notifies only a
```

_Explanation:_ the recipients are decided when the notification begins, so a cancel mid-notify applies from the next transition.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern as a source of events** | The transition, not the new state, is the interesting fact — `from`, `to` and the cause together. |
| 2 | **Subscription handles** | Returning a closure that captures the id keeps the caller from ever holding an index that shifts. |
| 3 | **Map iteration is unordered** | Storing listeners in a map buys O(1) cancel but costs order; the ids have to be sorted to restore it. |
| 4 | **Snapshot iteration** | Copying the recipients before delivering makes subscribe/cancel from inside a listener well defined instead of undefined. |
| 5 | **Idempotent cleanup** | `delete` on an absent key is a no-op, which is exactly what makes a double cancel harmless. |
| 6 | **All-or-nothing effects** | The counter, the state and the notification move together, or none of them do. |

## Hint

`delete` while ranging a map is legal — but you are not ranging the map. Decide who
gets this notification before you deliver any of it.

## Validate

```bash
make verify
```
