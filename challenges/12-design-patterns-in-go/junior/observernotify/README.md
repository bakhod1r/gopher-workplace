# Notifying Observers

**Level:** junior  
**Topic:** 12-design-patterns-in-go — observer

## Context

The job runner has to tell the metrics collector, the audit log and the progress bar
when something happens. Calling all three by hand ties the runner to each of them.
With an observer list the runner publishes once, and whoever cares attaches.

## Task

Implement the stub(s) in [observernotify.go](observernotify.go):

1. Implement `ObserverFunc.OnEvent` and `Recorder.OnEvent`.
2. Implement `Attach` (ignoring nil observers), `Count`, and `Notify`, which
   delivers to every observer in attachment order.

The zero `Subject` must work without a constructor, attaching the same observer
twice must notify it twice, and an observer only sees events published after it
attached.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
var s Subject
r := &Recorder{}
s.Attach(r)
s.Notify("started"); s.Notify("stopped")
Output: r.Events == ["started", "stopped"]
```

**Example 2:**

```
s.Attach(first); s.Attach(second); s.Attach(third)
s.Notify("x")
Output: first, then second, then third
```

**Example 3:**

```
var s Subject
s.Notify("nobody listening")
Output: nothing happens, no panic
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | The subject knows an interface, not the observers — publishers and subscribers stay decoupled. |
| 2 | **Interfaces and adapters** | `ObserverFunc` lets a plain function be an observer, exactly like `http.HandlerFunc`. |
| 3 | **Useful zero values** | A nil observer slice appends fine, so `var s Subject` needs no constructor. |
| 4 | **Delivery order** | A slice preserves attachment order; a map would not, and the order is part of the contract here. |
| 5 | **Nil guards** | Ignoring a nil observer at `Attach` keeps `Notify` free of checks. |
| 6 | **Pointer receivers** | Both `Subject` and `Recorder` mutate, so their methods take pointers. |

## Hint

`Notify` is a `range` and one call — everything else was decided at `Attach`.

## Validate

```bash
make verify
```
