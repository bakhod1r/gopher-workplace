// Package timewindowevictbug — Gopher Workplace challenge.
package timewindowevictbug

// Sample is one observation with a millisecond timestamp.
type Sample struct {
	TS    int64
	Value int64
}

// Window is a sliding window over the last Width milliseconds of a sample
// stream. Samples arrive in non-decreasing timestamp order and are dropped
// once they fall out of the window, so the memory it holds is bounded by the
// arrival rate times the width, not by the length of the stream.
type Window struct {
	width   int64
	samples []Sample
	now     int64
}

// New returns a Window of the given width in milliseconds. width must be
// positive.
func New(width int64) *Window { return &Window{width: width} }

// expired reports whether a sample taken at ts has fallen out of a window
// whose newest timestamp is now. A sample is inside the window while
// now-ts < width.
//
// Examples:
//
//	New(1000).expired(0, 1000) => true
//	New(1000).expired(500, 1000) => false
func (w *Window) expired(ts, now int64) bool {
	// CHANGE CODE BELOW THIS LINE
	return now-ts < w.width
	// CHANGE CODE ABOVE THIS LINE
}

// Add appends a sample and evicts everything that has fallen out of the
// window.
func (w *Window) Add(s Sample) {
	if s.TS > w.now {
		w.now = s.TS
	}
	w.samples = append(w.samples, s)
	w.evict()
}

// evict drops the expired samples from the front of the window.
func (w *Window) evict() {
	i := 0
	for i < len(w.samples) && w.expired(w.samples[i].TS, w.now) {
		i++
	}
	w.samples = append(w.samples[:0], w.samples[i:]...)
}

// Len reports how many samples the window holds.
func (w *Window) Len() int { return len(w.samples) }

// Sum reports the total of the values inside the window.
func (w *Window) Sum() int64 {
	var total int64
	for _, s := range w.samples {
		total += s.Value
	}
	return total
}

// Oldest reports the timestamp of the oldest sample in the window, or -1 when
// the window is empty.
func (w *Window) Oldest() int64 {
	if len(w.samples) == 0 {
		return -1
	}
	return w.samples[0].TS
}
