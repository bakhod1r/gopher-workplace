package growthdoublingbug

import (
	"testing"
	"time"
)

func TestAddKeepsSamples(t *testing.T) {
	var s Samples
	for i := int64(0); i < 20; i++ {
		s.Add(i)
	}
	if s.Len() != 20 {
		t.Fatalf("Len = %d, want 20", s.Len())
	}
	for i := 0; i < 20; i++ {
		if s.buf[i] != int64(i) {
			t.Fatalf("sample %d = %d, want %d", i, s.buf[i], i)
		}
	}
}

func TestAddGrowsGeometrically(t *testing.T) {
	var s Samples
	growths := 0
	last := s.Cap()
	for i := 0; i < 100000; i++ {
		s.Add(int64(i))
		if s.Cap() != last {
			growths++
			last = s.Cap()
		}
	}
	if growths > 40 {
		t.Errorf("grew %d times for 100000 samples — geometric growth needs a few dozen at most", growths)
	}
}

func TestAddScales(t *testing.T) {
	done := make(chan int, 1)
	go func() {
		var s Samples
		for i := 0; i < 400000; i++ {
			s.Add(int64(i))
		}
		done <- s.Len()
	}()
	select {
	case n := <-done:
		if n != 400000 {
			t.Errorf("Len = %d, want 400000", n)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("adding 400000 samples took over 3s — growth must be geometric, not by a fixed step")
	}
}

func TestAddStartsWithAUsefulCapacity(t *testing.T) {
	var s Samples
	s.Add(1)
	if s.Cap() < 8 {
		t.Errorf("Cap = %d, want at least 8", s.Cap())
	}
}
