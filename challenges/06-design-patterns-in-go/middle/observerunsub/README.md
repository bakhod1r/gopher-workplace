# Unsubscribing

**Level:** middle  
**Topic:** 06-design-patterns-in-go — observer

## Context

Observers come and go: a websocket connection subscribes on open and must be gone on
close, or the subject holds it alive forever. Removing "the observer" by value does
not work — the same observer may be attached twice, and interface values are not
reliably comparable. The subject hands back a handle instead.

## Task

Implement the stub(s) in [observerunsub.go](observerunsub.go):

1. Choose the `Subject` field(s) and implement `NewSubject`.
2. Implement `Subscribe`, returning a `Subscription` whose `Cancel` detaches exactly
   that registration. A nil observer is not registered, and its handle is still safe
   to cancel.
3. Implement `Count` and `Notify` (subscription order preserved).

`Cancel` must be idempotent, must release the observer so it can be collected, and
cancelling one of two subscriptions of the same observer must leave the other alive.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
sub := s.Subscribe(o)
s.Notify("a"); sub.Cancel(); s.Notify("b")
Output: o saw only "a"
```

**Example 2:**

```
s.Subscribe(a); subB := s.Subscribe(b); s.Subscribe(c)
subB.Cancel(); s.Notify("x")
Output: a and c notified, in that order; Count() == 2
```

**Example 3:**

```
sub := s.Subscribe(r); s.Subscribe(r)
sub.Cancel(); s.Notify("x")
Output: r sees exactly one event
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | Subscription lifetime is part of the pattern; without removal the subject is a leak. |
| 2 | **Handles over values** | Returning an opaque handle identifies *this registration*, not "an observer equal to that one". |
| 3 | **Interface comparability** | Comparing interface values panics for uncomparable dynamic types — another reason not to remove by value. |
| 4 | **Maps with generated keys** | An incrementing id and a `map[int]Observer` make removal O(1); a slice needs an index search. |
| 5 | **Deterministic order** | Delivery order is specified, so a map alone is not enough — the order has to come from somewhere. |
| 6 | **Idempotent cleanup** | `Cancel` is called from `defer` and from error paths, so twice must be as safe as once. |
| 7 | **Releasing references** | Leaving a cancelled entry in place keeps the observer reachable — the leak this API exists to prevent. |

## Hint

Give each subscription an id at `Subscribe` time, and let `Cancel` close over it.

## Validate

```bash
make verify
```
