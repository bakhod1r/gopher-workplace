// Package dropoldest — Gopher Workplace challenge.
package dropoldest

// Sink is the bounded hand-off between the metrics collector and the exporter.
// When the exporter falls behind, the sink must not block the collector and
// must not grow: it drops. Which sample it drops is the whole design — a
// dashboard showing the current state of the system needs the *newest* samples,
// so the oldest are the ones that go.
//
// Offer is called from the collector goroutine only; the exporter drains
// Samples concurrently.
type Sink struct {
	ch chan int
}

// NewSink returns a sink holding at most capacity samples.
func NewSink(capacity int) *Sink {
	return &Sink{ch: make(chan int, capacity)}
}

// Samples is the exporter's end of the sink.
func (s *Sink) Samples() <-chan int { return s.ch }

// Offer records one sample, never blocking. If the sink is full the oldest
// buffered sample is discarded to make room for this one.
//
// Examples:
//
//	s := NewSink(2); s.Offer(1); s.Offer(2); s.Offer(3)  => buffer holds 2,3
func (s *Sink) Offer(v int) {
	// CHANGE CODE BELOW THIS LINE
	select {
	case s.ch <- v:
	default:
		// The exporter is behind and the buffer is full.
		return
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Close ends the stream. No Offer may follow.
func (s *Sink) Close() { close(s.ch) }
