# Detaching Mid-Notify

**Level:** senior  
**Topic:** 12-design-patterns-in-go — observer

## Context

Observers unsubscribe from inside their own handler — a one-shot waiter detaching
after it fires is the common case. Since that shipped, monitoring shows observers
missing events at random: whichever observer sits *after* a self-detaching one is
skipped, and an observer attached during a notify receives the event it was not
subscribed for.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[observermutatebug.go](observermutatebug.go). Find it and fix it.

Required behaviour during a single `Notify`:

- every observer attached when `Notify` started, and still attached when its turn
  comes, receives the event exactly once;
- an observer detached mid-notify before its turn does **not** receive it;
- an observer attached mid-notify does **not** receive the current event.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a detaches itself, then b and c follow
s.Notify("x")

Want: a, b, c
Got:  a, c      // b was skipped by the index shift
```

**Example 2:**

```
a attaches "late" during delivery
s.Notify("x")

Want: a, b
Got:  a, b, late
```

**Example 3:**

```
a detaches b before b runs
s.Notify("x")
Output: a, c      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | Handlers can mutate the subscriber list, so delivery has to define what "the current set" means. |
| 2 | **Iterating a mutating slice** | Removing element `i` shifts everything after it; an index loop over the live slice then skips one. |
| 3 | **Snapshot iteration** | Copying the registration ids fixes the set for this delivery, so later attaches wait for the next event. |
| 4 | **Liveness re-check** | A snapshot alone would still deliver to observers detached mid-notify — each id has to be re-checked. |
| 5 | **Re-entrancy** | `Notify` is effectively re-entrant through handlers; state it touches must be safe to read mid-flight. |
| 6 | **Identity over position** | Ids survive reordering; indices do not. |

## Hint

The set to deliver to is fixed when `Notify` starts; whether each member is still
attached is not.

## Validate

```bash
make verify
```
