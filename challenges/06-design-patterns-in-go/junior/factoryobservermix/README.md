# Name the Observers in Config

**Level:** junior  
**Topic:** 06-design-patterns-in-go — factory + observer

## Context

An event pipeline that deployments configure rather than recompile. Which
listeners attach — an audit log, an uppercasing mirror, a bare counter — comes
from a config file as a list of names, so something has to turn `"log"` into a
`Handler`: that is a **factory**.

The pipeline itself only publishes. It keeps a list of `Handler` and calls every
one of them, never learning which kinds it got or what they did: that is the
**observer** pattern. The two meet in `SubscribeKind`, where a name becomes a
handler and the handler becomes an anonymous observer.

## Task

Implement the stubs in [factoryobservermix.go](factoryobservermix.go):

1. `NewHandler` — `"log"` appends `"<kind>: <payload>"` to `rec.Lines`, `"upper"`
   appends the uppercased payload, `"count"` increments `rec.Count` and records
   nothing. Any other name is `nil, ErrUnknownKind`; a nil recorder is
   `nil, ErrNilRecorder`.
2. `(*Subject).Count` — how many observers are attached.
3. `(*Subject).Subscribe` — attach the handler; a nil handler is refused with
   `ErrNilHandler` and **not** attached.
4. `(*Subject).SubscribeKind` — build through the factory, then attach. A kind the
   factory refuses attaches nothing.
5. `(*Subject).Notify` — call every observer in subscription order and report how
   many were called.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
h, _ := NewHandler("log", rec); h.Handle(Event{"order", "42"})
Output: rec.Lines == ["order: 42"]
```

**Example 2:**

```
s.SubscribeKind("log", rec); s.SubscribeKind("count", rec)
s.Notify(Event{"order", "42"})
Output: 2 — rec.Lines == ["order: 42"], rec.Count == 1
```

**Example 3:**

```
s.SubscribeKind("mystery", rec)
Output: ErrUnknownKind — and s.Count() is still 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | A configuration string resolves to an implementation at run time; the caller depends on `Handler`, not on the three variants. |
| 2 | **Refusing unknown names** | Falling back to a default handler for a misspelled kind silently drops the listener somebody asked for. |
| 3 | **Observer pattern** | The subject holds a slice of an interface and calls it. It has no idea what any observer does, and adding a fourth kind does not touch it. |
| 4 | **Func-to-interface adapter** | `HandlerFunc` lets a closure be a `Handler`, so a factory can return behaviour without declaring a type per kind. |
| 5 | **Validate before mutating** | `SubscribeKind` must resolve the kind *first*; a failed build that still grew the slice leaves a nil observer to panic on the next `Notify`. |
| 6 | **Nil in an interface slice** | A nil `Handler` stored now is a nil-pointer panic later, far from the call that caused it — which is why `Subscribe` refuses it. |
| 7 | **Order is part of the contract** | Observers run in subscription order, so the slice append order is the guarantee the tests check. |

## Hint

`NewHandler` is a `switch` returning `HandlerFunc` closures that capture `rec`.
`SubscribeKind` is `NewHandler` followed by `Subscribe` — with an early `return`
on the error, before the append.

## Validate

```bash
make verify
```
