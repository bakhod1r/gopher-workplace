// Package timewindowevictbug — Gopher Workplace challenge.
package timewindowevictbug

// Sample is one observation stamped with a monotonic timestamp in
// milliseconds.
type Sample struct {
	TS    int64
	Value float64
}

// Window keeps the samples observed within a fixed horizon of the newest
// timestamp. Anything older is dropped, so the memory the window holds is a
// function of the arrival rate and the horizon, not of uptime.
type Window struct {
	horizon int64
	samples []Sample
	evicted int64
}

// NewWindow returns a window that retains samples within horizon
// milliseconds of the newest one. A horizon below 1 is treated as 1.
//
// Examples:
//
//	NewWindow(1000).Len() => 0
func NewWindow(horizon int64) *Window {
	if horizon < 1 {
		horizon = 1
	}
	return &Window{horizon: horizon}
}

// Len reports how many samples the window is holding.
func (w *Window) Len() int { return len(w.samples) }

// Evicted reports how many samples have aged out since the window was
// created.
func (w *Window) Evicted() int64 { return w.evicted }

// Oldest returns the oldest retained sample and whether there is one.
//
// Examples:
//
//	w := NewWindow(10); w.Add(5, 1); w.Oldest() => Sample{5, 1}, true
func (w *Window) Oldest() (Sample, bool) {
	if len(w.samples) == 0 {
		return Sample{}, false
	}
	return w.samples[0], true
}

// Add records a sample and drops everything that has fallen outside the
// horizon. Timestamps arrive in non-decreasing order.
//
// Examples:
//
//	w := NewWindow(10); w.Add(1, 1); w.Add(20, 2); w.Len() => 1
//	w := NewWindow(10); w.Add(1, 1); w.Add(5, 2); w.Len() => 2
func (w *Window) Add(ts int64, v float64) {
	w.samples = append(w.samples, Sample{TS: ts, Value: v})
	cutoff := ts - w.horizon
	// CHANGE CODE BELOW THIS LINE
	for len(w.samples) > 0 && w.samples[len(w.samples)-1].TS < cutoff {
		// CHANGE CODE ABOVE THIS LINE
		w.samples = w.samples[1:]
		w.evicted++
	}
}

// Sum adds up the values of every retained sample.
//
// Examples:
//
//	w := NewWindow(10); w.Add(1, 2); w.Add(2, 3); w.Sum() => 5
func (w *Window) Sum() float64 {
	var total float64
	for _, s := range w.samples {
		total += s.Value
	}
	return total
}

// Mean returns the average value over the retained window, or 0 when empty.
//
// Examples:
//
//	w := NewWindow(10); w.Add(1, 2); w.Add(2, 4); w.Mean() => 3
func (w *Window) Mean() float64 {
	if len(w.samples) == 0 {
		return 0
	}
	return w.Sum() / float64(len(w.samples))
}
