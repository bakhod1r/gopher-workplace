package streamingmedianbug

import (
	"sort"
	"testing"
)

func reference(xs []int) float64 {
	s := append([]int(nil), xs...)
	sort.Ints(s)
	n := len(s)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return float64(s[n/2])
	}
	return float64(s[n/2-1]+s[n/2]) / 2
}

func TestEmptyAndSingle(t *testing.T) {
	m := NewMedian()
	if got := m.Value(); got != 0 {
		t.Errorf("Value on empty = %v, want 0", got)
	}
	m.Push(5)
	if got := m.Value(); got != 5 {
		t.Errorf("Value after one sample = %v, want 5", got)
	}
	if m.Len() != 1 {
		t.Errorf("Len = %d, want 1", m.Len())
	}
}

func TestThreeSamples(t *testing.T) {
	m := NewMedian()
	got := m.PushAll([]int{1, 2, 3})
	if got != 2 {
		t.Errorf("Value = %v, want 2", got)
	}
}

func TestSmallStreams(t *testing.T) {
	streams := [][]int{
		{4, 1, 3, 2},
		{7, 7, 7, 7, 7},
		{10, -3, 5, 5, 0, 9},
		{1, 2, 3, 4, 5, 6, 7},
	}
	for _, xs := range streams {
		m := NewMedian()
		got := m.PushAll(xs)
		want := reference(xs)
		if got != want {
			t.Errorf("Value over %v = %v, want %v — the two halves are out of balance", xs, got, want)
		}
	}
}

func TestHalvesStayBalanced(t *testing.T) {
	m := NewMedian()
	for i := 0; i < 1000; i++ {
		m.Push(i)
		lo, hi := m.Halves()
		if d := lo - hi; d > 1 || d < -1 {
			t.Fatalf("after %d samples Halves = (%d, %d), want a difference of at most 1 — the rebalance step lets the upper half run away", i+1, lo, hi)
		}
	}
}

// TestMedianAtScale is the staff dial: the estimator must agree with a sorted
// reference exactly, over 100000 samples, at every checkpoint.
func TestMedianAtScale(t *testing.T) {
	const n = 100000

	xs := make([]int, 0, n)
	seed := uint64(1)
	m := NewMedian()
	for i := 0; i < n; i++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		v := int(seed>>33) % 1000000
		xs = append(xs, v)
		m.Push(v)

		if (i+1)%20000 == 0 {
			got, want := m.Value(), reference(xs)
			if got != want {
				t.Fatalf("Value after %d samples = %v, want %v — the median has drifted off the middle of the stream", i+1, got, want)
			}
		}
	}
	if m.Len() != n {
		t.Errorf("Len = %d, want %d", m.Len(), n)
	}
}

func TestMonotonicStreamAtScale(t *testing.T) {
	const n = 100000
	m := NewMedian()
	for i := 1; i <= n; i++ {
		m.Push(i)
	}
	// 1..100000 has median (50000+50001)/2.
	if got, want := m.Value(), 50000.5; got != want {
		t.Errorf("Value over 1..%d = %v, want %v — an ascending stream pushes every sample into the upper half and the rebalance never catches up", n, got, want)
	}
}
