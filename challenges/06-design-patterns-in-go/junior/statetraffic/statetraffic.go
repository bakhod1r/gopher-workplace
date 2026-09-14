// Package statetraffic — Gopher Workplace challenge.
package statetraffic

// Light is one lamp of the signal.
type Light int

// The three lights, in the order the signal cycles through them.
const (
	Green Light = iota
	Yellow
	Red
)

// String renders the light as "green", "yellow" or "red"; any other value
// renders as "unknown".
func (l Light) String() string {
	// TODO(candidate): map the constant to its name.
	panic("not implemented")
}

// Signal is a traffic light that advances on ticks rather than on external
// events: each light holds for a fixed number of ticks, then hands over to the
// next one in the cycle green → yellow → red → green.
type Signal struct {
	light    Light
	elapsed  int
	changes  int
	duration [3]int
}

// NewSignal returns a signal showing Green with zero ticks elapsed, where each
// light holds for the given number of ticks. A duration below 1 is clamped to 1:
// every light is shown for at least one tick.
func NewSignal(green, yellow, red int) *Signal {
	// TODO(candidate): store the clamped durations and start on Green.
	panic("not implemented")
}

// Light reports the light currently showing.
func (s *Signal) Light() Light {
	// TODO(candidate): return the current light.
	panic("not implemented")
}

// Elapsed reports how many ticks the current light has been showing.
func (s *Signal) Elapsed() int {
	// TODO(candidate): return the ticks spent in the current light.
	panic("not implemented")
}

// Changes reports how many times the signal has changed light since it was built.
func (s *Signal) Changes() int {
	// TODO(candidate): return the number of transitions performed.
	panic("not implemented")
}

// Tick advances the signal by one tick. When the current light has been showing
// for its full duration, the signal moves to the next light in the cycle, the
// elapsed count restarts at zero, and Changes goes up by one.
//
// Examples:
//
//	s := NewSignal(2, 1, 3)
//	s.Light()          => Green
//	s.Tick()           // elapsed 1, still Green
//	s.Tick()           // Green served its 2 ticks => Yellow, elapsed 0, Changes 1
//	s.Tick()           // Yellow served its 1 tick => Red, elapsed 0, Changes 2
func (s *Signal) Tick() {
	// TODO(candidate): advance one tick and hand over when the duration is met.
	panic("not implemented")
}

// TickN advances the signal by n ticks. A non-positive n does nothing.
func (s *Signal) TickN(n int) {
	// TODO(candidate): apply Tick n times.
	panic("not implemented")
}
