# The Recover That Guards Nothing

## Intuition

`recover` is only meaningful inside a deferred call of the function that is
currently panicking. The code sets up such a function — and then calls it and lets
it return immediately, running the `defer` (with nothing to recover) before
`o.OnEvent(event)` is ever reached.

By the time the observer panics, the protective frame is gone. The panic unwinds
`Notify` and the process dies, exactly as if no `recover` had been written.

## Approach

1. Move the observer call **inside** the protective closure.
2. Leave the deferred recover as it is: it now runs while that closure is unwinding.
3. Each iteration gets its own frame, so containment is per observer.

## Solution

```go
for i, o := range s.observers {
	func() {
		defer func() {
			if r := recover(); r != nil {
				s.Failures = append(s.Failures, fmt.Sprintf("observer %d: %v", i, r))
			}
		}()
		o.OnEvent(event)
	}()
}
```

## Walkthrough

`a`, `panicking`, `c`: the first closure runs `a` and returns normally. The second
calls `panicking`, which panics; the panic starts unwinding that closure, its
deferred function runs, `recover` returns `"boom"`, and the closure returns normally.
The loop continues to `c`. `Failures` ends up with one entry naming observer 1.

The per-iteration closure is what makes "continue with the next observer" work.
A single `defer recover()` at the top of `Notify` would catch the panic but the loop
would already have been unwound — one bad plugin would still silence everyone after it.

## Pitfalls

- One `defer func(){ recover() }()` at the top of `Notify`: the panic is contained,
  the remaining observers are not notified.
- Calling `recover()` directly in the loop body rather than in a deferred function —
  it returns nil and does nothing.
- Recovering and then detaching the observer: reasonable policy, but not this
  contract, and the test checks the observer stays attached.
- Re-panicking after recording, which defeats the containment.
- Capturing the loop variable in a way that reports the wrong index — with Go's
  per-iteration loop variables this is safe, but it is worth knowing why.
- Assuming `panic(nil)` cannot be recovered: since Go 1.21 it surfaces as a
  `*runtime.PanicNilError`, so `recover() != nil` holds.
