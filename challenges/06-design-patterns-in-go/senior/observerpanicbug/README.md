# The Recover That Guards Nothing

**Level:** senior  
**Topic:** 06-design-patterns-in-go — observer

## Context

Observers are third-party plugins, so `Notify` was written to contain their
failures: recover the panic, record it, carry on. One bad plugin still takes the
whole publisher down, and `Failures` is always empty. The `recover` is right there
in the code.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[observerpanicbug.go](observerpanicbug.go). Find it and fix it.

A panicking observer must be contained: the panic recovered, an entry appended to
`Failures` naming the observer's position and the recovered value, delivery continued
with the next observer, and the observer left attached.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Attach(a); s.Attach(panicking); s.Attach(c)
s.Notify("x")

Want: a and c both called, one entry in Failures
Got:  panic: boom — the process dies at the second observer
```

**Example 2:**

```
s.Attach(panicking); s.Notify("x"); s.Notify("y")

Want: two entries in Failures, Count() == 1
Got:  crash on the first notify
```

**Example 3:**

```
three well-behaved observers
s.Notify("x")
Output: all three called, no failures      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | A subject calling untrusted code has to define what happens when that code misbehaves. |
| 2 | **defer and recover** | `recover` only works inside a function whose deferred call runs *while* the panic is unwinding it. |
| 3 | **Function scope** | A closure that sets up a `defer` and returns has already run its deferred call — it protects nothing afterwards. |
| 4 | **Per-iteration containment** | The recover has to wrap each observer call, not the loop, or one panic ends the delivery. |
| 5 | **Recording failures** | The recovered value plus the observer's position is what makes the failure actionable. |
| 6 | **panic(nil)** | Since Go 1.21 a nil panic value becomes a `*runtime.PanicNilError`, so `recover() != nil` still detects it. |

## Hint

Ask which function the `defer` is attached to, and when that function returns.

## Validate

```bash
make verify
```
