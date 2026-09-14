# Traffic Light Cycle

## Intuition

Two shapes of state machine show up constantly. The first is event-driven: an
event arrives and a table says where it leads. The second — this one — is
*self-driving*: the state knows how long it lasts and who comes next, and the only
input is a clock. Modelling it as data (a duration per light, a fixed successor)
removes every conditional from `Tick`.

Because the states are `iota` constants in cycle order, "who comes next" is
`(light + 1) % 3` and "how long does this one last" is `duration[light]`. Both are
index arithmetic, not branching.

## Approach

1. `String` switches over the three constants, defaulting to `"unknown"`.
2. `NewSignal` clamps each duration with a small helper, stores them in the array
   indexed by light, and leaves `light`, `elapsed` and `changes` at their zero values —
   which already means "Green, fresh".
3. `Tick` increments `elapsed`; if it reached `duration[light]`, advance the light
   modulo 3, zero `elapsed`, and count the change.
4. `TickN` loops `Tick`; `for range n` with a non-positive n runs zero times, so the
   guard is free.

## Solution

```go
func (l Light) String() string {
	switch l {
	case Green:
		return "green"
	case Yellow:
		return "yellow"
	case Red:
		return "red"
	default:
		return "unknown"
	}
}

func NewSignal(green, yellow, red int) *Signal {
	return &Signal{duration: [3]int{max(green, 1), max(yellow, 1), max(red, 1)}}
}

func (s *Signal) Light() Light { return s.light }
func (s *Signal) Elapsed() int { return s.elapsed }
func (s *Signal) Changes() int { return s.changes }

func (s *Signal) Tick() {
	s.elapsed++
	if s.elapsed >= s.duration[s.light] {
		s.light = (s.light + 1) % 3
		s.elapsed = 0
		s.changes++
	}
}

func (s *Signal) TickN(n int) {
	for range n {
		s.Tick()
	}
}
```

Note that the method `Light` and the type `Light` share a name; that is legal, since
the method name lives in the type's method set, not in package scope.

## Walkthrough

`NewSignal(2, 1, 3)` stores `duration = [2 1 3]`, and the zero value of `light` is
`Green` (0), so nothing else needs initialising.

First `Tick`: `elapsed` becomes 1, which is below `duration[Green] == 2`, so the
light holds. Second `Tick`: `elapsed` becomes 2, meets the duration, so
`light = (0+1)%3 = Yellow`, `elapsed = 0`, `changes = 1`. Third `Tick`: `elapsed`
becomes 1, meets `duration[Yellow] == 1`, so `light = Red`. Three more ticks serve
red and wrap `(2+1)%3 = 0` back to green — `changes == 3`, `elapsed == 0`, exactly
the state the signal started in.

## Pitfalls

- Testing `s.elapsed > s.duration[s.light]` instead of `>=`, which shows every light
  for one tick too long and puts the cycle permanently out of phase.
- Advancing the light *before* incrementing `elapsed`, so the first tick already
  hands over.
- Forgetting to zero `elapsed` on a hand-over; the new light then inherits the old
  count and changes again immediately.
- Writing the successor as a chain of `if`s and omitting the red → green arm, which
  parks the signal on red forever.
- Accepting a duration of 0: `elapsed++` then `0 >= 0` fires every tick, and clamping
  is what keeps `Tick` honest.
- Making `Tick` a value receiver — the counters would be updated on a copy and the
  caller's signal would never move.
- Reimplementing the tick loop inside `TickN` instead of calling `Tick`; the two then
  drift apart the moment the rule changes.
