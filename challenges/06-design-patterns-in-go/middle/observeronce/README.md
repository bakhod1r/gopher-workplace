# One-Shot and Conditional Observers

**Level:** middle  
**Topic:** 12-design-patterns-in-go — observer

## Context

"Tell me when this job finishes" is a one-shot subscription — leaving it attached
leaks a closure per request. "Tell me while the deploy is running" is conditional.
Both are the same registration list with an extra rule about when the entry expires.

## Task

Implement the stub(s) in [observeronce.go](observeronce.go):

1. Choose the `Subject` field(s).
2. Implement `Attach` (permanent), `Once` (next event only), and `While` (until the
   predicate rejects an event — the rejecting event is **not** delivered).
3. Implement `Count` (live registrations) and `Notify`, delivering in registration
   order and dropping expired registrations afterwards.

A one-shot must be detached **before** it is called, so a re-entrant `Notify` from
inside it cannot deliver to it twice.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Once(o); s.Notify("a"); s.Notify("b")
Output: o saw ["a"], Count() == 0
```

**Example 2:**

```
s.While(o, func(e string) bool { return strings.HasPrefix(e, "job.") })
s.Notify("job.started"); s.Notify("user.login"); s.Notify("job.again")
Output: o saw ["job.started"], Count() == 0
```

**Example 3:**

```
s.Once(ObserverFunc(func(e string) { if e == "a" { s.Notify("re-entrant") } }))
s.Notify("a")
Output: the one-shot ran exactly once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | Registration lifetime is a property of the registration, not of the observer. |
| 2 | **Re-entrancy** | Publishing from inside a handler re-enters `Notify`; detaching first is what makes a one-shot really once. |
| 3 | **Predicates as policy** | `While` stores a `func(string) bool` next to the observer — behaviour as data. |
| 4 | **Iterating while mutating** | Deliver from a snapshot and rebuild the list afterwards, rather than deleting mid-loop. |
| 5 | **Useful zero values** | `var s Subject` must publish and count without a constructor. |
| 6 | **Expiry semantics** | The event that trips the predicate is not delivered; the event that trips a one-shot is. |

## Hint

Decide what stays attached before you start delivering.

## Validate

```bash
make verify
```
