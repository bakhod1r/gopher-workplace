package timewindowevictbug

import (
	"testing"
	"time"
)

func TestEmptyWindow(t *testing.T) {
	w := New(1000)
	if w.Len() != 0 || w.Sum() != 0 || w.Oldest() != -1 {
		t.Errorf("Len = %d, Sum = %d, Oldest = %d, want 0, 0, -1", w.Len(), w.Sum(), w.Oldest())
	}
}

func TestSingleSampleStays(t *testing.T) {
	w := New(1000)
	w.Add(Sample{TS: 0, Value: 7})
	if w.Len() != 1 || w.Sum() != 7 {
		t.Errorf("Len = %d, Sum = %d, want 1 and 7", w.Len(), w.Sum())
	}
}

func TestSamplesInsideTheWindowAreKept(t *testing.T) {
	w := New(1000)
	for _, ts := range []int64{0, 500, 900} {
		w.Add(Sample{TS: ts, Value: 1})
	}
	if w.Len() != 3 || w.Sum() != 3 {
		t.Errorf("Len = %d, Sum = %d, want 3 and 3 — nothing here is older than the width", w.Len(), w.Sum())
	}
	if w.Oldest() != 0 {
		t.Errorf("Oldest = %d, want 0", w.Oldest())
	}
}

func TestSampleExactlyOneWidthOldIsEvicted(t *testing.T) {
	w := New(1000)
	w.Add(Sample{TS: 0, Value: 5})
	w.Add(Sample{TS: 1000, Value: 9})
	if w.Len() != 1 || w.Sum() != 9 {
		t.Errorf("Len = %d, Sum = %d, want 1 and 9 — now-ts == width is outside the window", w.Len(), w.Sum())
	}
	if w.Oldest() != 1000 {
		t.Errorf("Oldest = %d, want 1000", w.Oldest())
	}
}

func TestWindowStaysBoundedOverALongStream(t *testing.T) {
	const n = 200000
	const width = 1000
	done := make(chan int, 1)
	go func() {
		w := New(width)
		for i := 0; i < n; i++ {
			w.Add(Sample{TS: int64(i), Value: 1})
			if w.Len() > width {
				done <- w.Len()
				return
			}
		}
		done <- w.Len()
	}()
	select {
	case got := <-done:
		if got > width {
			t.Errorf("Len = %d after a %d-sample stream, want at most %d — a window that never evicts grows with the stream", got, n, width)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d samples did not finish in 3s — eviction must keep the window bounded", n)
	}
}

func TestOldestTracksTheWindowEdge(t *testing.T) {
	w := New(100)
	for ts := int64(0); ts <= 500; ts += 50 {
		w.Add(Sample{TS: ts, Value: 1})
	}
	if got := w.Oldest(); got != 450 {
		t.Errorf("Oldest = %d, want 450", got)
	}
}
