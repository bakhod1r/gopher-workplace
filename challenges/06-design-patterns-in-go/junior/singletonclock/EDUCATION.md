# The Injectable Global Clock

## Intuition

A singleton becomes untestable exactly when it cannot be replaced. Adding one seam —
`Set`, returning its own undo — keeps the convenience of `singletonclock.Now()` at
every call site while letting a test pin time down for the length of a function.

Returning a restore closure rather than exposing a `Reset()` is what makes nesting
work: each `Set` remembers the value *it* replaced, so restores unwind like a stack
regardless of how they interleave with `defer`.

## Approach

1. `Fixed.Now` returns `f.T`; `Stepper.Now` returns `Start + calls*Step` and increments.
2. `Set` captures `current`, substitutes the real clock for nil, assigns, and returns
   a closure that puts the captured value back.
3. `Now` calls `current.Now()`; `Since` is `Now().Sub(t)`.

## Solution

```go
func (f Fixed) Now() time.Time { return f.T }

func (s *Stepper) Now() time.Time {
	t := s.Start.Add(time.Duration(s.calls) * s.Step)
	s.calls++
	return t
}

func Set(c Clock) (restore func()) {
	previous := current
	if c == nil {
		c = realClock{}
	}
	current = c
	return func() { current = previous }
}

func Now() time.Time { return current.Now() }

func Since(t time.Time) time.Duration { return Now().Sub(t) }
```

## Walkthrough

`restoreOuter := Set(outer)` captures the real clock; `restoreInner := Set(inner)`
captures `outer`. Calling `restoreInner()` restores `outer`, and the deferred
`restoreOuter()` later restores the real clock. Nothing needs to know how deep the
nesting went.

`Since` goes through `Now` rather than `time.Since`, which is what makes the stepping
test work: two calls to `Since` advance the clock, exactly as two calls to `Now` would.

## Pitfalls

- A `Reset()` that installs the real clock unconditionally: nested tests then restore
  the wrong clock.
- Capturing `current` *after* assigning the new one, so restore is a no-op.
- `Since` calling `time.Since(t)` directly, bypassing the seam the package exists to provide.
- Value receiver on `Stepper.Now`, so the call counter never advances.
- Leaving `current` nil-able, so a `Set(nil)` turns every later `Now` into a panic.
- Reading `current` into a local at package init and using that — the seam is then dead.
- Note this seam is not safe for concurrent `Set` and `Now`; making it so needs a
  mutex or an `atomic.Value`, which is a later exercise.
