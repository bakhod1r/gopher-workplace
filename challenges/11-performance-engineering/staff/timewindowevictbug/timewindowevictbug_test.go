package timewindowevictbug

import "testing"

func TestWindowKeepsRecentSamples(t *testing.T) {
	w := NewWindow(10)
	w.Add(1, 1)
	w.Add(5, 2)
	w.Add(9, 3)
	if got, want := w.Len(), 3; got != want {
		t.Errorf("Len = %d, want %d — nothing has aged out yet", got, want)
	}
	if got, want := w.Sum(), 6.0; got != want {
		t.Errorf("Sum = %v, want %v", got, want)
	}
	if got, want := w.Mean(), 2.0; got != want {
		t.Errorf("Mean = %v, want %v", got, want)
	}
}

func TestEmptyWindow(t *testing.T) {
	w := NewWindow(10)
	if _, ok := w.Oldest(); ok {
		t.Errorf("Oldest on an empty window reported a sample")
	}
	if got := w.Mean(); got != 0 {
		t.Errorf("Mean on empty = %v, want 0", got)
	}
}

func TestOldSamplesAgeOut(t *testing.T) {
	w := NewWindow(10)
	w.Add(1, 1)
	w.Add(20, 2)
	if got, want := w.Len(), 1; got != want {
		t.Errorf("Len = %d, want %d — the sample at ts=1 is 19ms behind the horizon and must be dropped", got, want)
	}
	if s, ok := w.Oldest(); !ok || s.TS != 20 {
		t.Errorf("Oldest = %v, want the sample at ts=20", s)
	}
	if got, want := w.Evicted(), int64(1); got != want {
		t.Errorf("Evicted = %d, want %d", got, want)
	}
}

func TestSampleExactlyOnTheHorizonIsKept(t *testing.T) {
	w := NewWindow(10)
	w.Add(0, 1)
	w.Add(10, 2)
	if got, want := w.Len(), 2; got != want {
		t.Errorf("Len = %d, want %d — a sample exactly one horizon old is still inside the window", got, want)
	}
}

// TestWindowStaysBoundedAtScale is the staff dial: over a hundred thousand
// advancing timestamps the retained set must stay the size of the horizon, not
// the size of the stream.
func TestWindowStaysBoundedAtScale(t *testing.T) {
	const (
		n       = 100000
		horizon = 100
	)
	w := NewWindow(horizon)
	for i := 0; i < n; i++ {
		w.Add(int64(i), float64(i))
		if w.Len() > horizon+1 {
			t.Fatalf("after %d samples Len = %d, want at most %d — nothing is being evicted and the window grows with uptime", i+1, w.Len(), horizon+1)
		}
	}
	if got, want := w.Len(), horizon+1; got != want {
		t.Errorf("Len = %d, want %d", got, want)
	}
	if s, ok := w.Oldest(); !ok || s.TS != n-1-horizon {
		t.Errorf("Oldest = %v, want the sample at ts=%d — the window is retaining samples older than the horizon", s, n-1-horizon)
	}
	if got, want := w.Evicted(), int64(n-horizon-1); got != want {
		t.Errorf("Evicted = %d, want %d", got, want)
	}
}

func TestRetainedContentsAreTheNewest(t *testing.T) {
	const horizon = 5
	w := NewWindow(horizon)
	for i := 0; i < 1000; i++ {
		w.Add(int64(i), float64(i))
	}
	// The retained samples must be exactly ts 994..999.
	want := []int64{994, 995, 996, 997, 998, 999}
	if len(w.samples) != len(want) {
		t.Fatalf("Len = %d, want %d — old samples are still in the window", len(w.samples), len(want))
	}
	for i, ts := range want {
		if w.samples[i].TS != ts {
			t.Errorf("samples[%d].TS = %d, want %d", i, w.samples[i].TS, ts)
		}
	}
	if got, want := w.Sum(), 994.0+995+996+997+998+999; got != want {
		t.Errorf("Sum = %v, want %v — the window is summing samples that should have aged out", got, want)
	}
}
