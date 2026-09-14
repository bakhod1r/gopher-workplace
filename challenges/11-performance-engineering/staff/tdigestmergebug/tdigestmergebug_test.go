package tdigestmergebug

import (
	"math"
	"testing"
	"time"
)

func TestEmptyDigest(t *testing.T) {
	d := New(8)
	if d.Len() != 0 || d.TotalWeight() != 0 || d.Quantile(0.5) != 0 {
		t.Errorf("Len = %d, TotalWeight = %v, Quantile = %v, want 0, 0, 0", d.Len(), d.TotalWeight(), d.Quantile(0.5))
	}
}

func TestSingleSample(t *testing.T) {
	d := New(8)
	d.Add(42)
	if d.TotalWeight() != 1 || d.Quantile(0.5) != 42 {
		t.Errorf("TotalWeight = %v, Quantile = %v, want 1 and 42", d.TotalWeight(), d.Quantile(0.5))
	}
}

func TestAddKeepsEveryWeight(t *testing.T) {
	d := New(8)
	for i := 0; i < 500; i++ {
		d.Add(float64(i))
	}
	if got := d.TotalWeight(); got != 500 {
		t.Errorf("TotalWeight = %v, want 500 — compression may fold samples together, never drop them", got)
	}
}

func TestMergeKeepsEveryWeight(t *testing.T) {
	a, b := New(16), New(16)
	for i := 0; i < 1000; i++ {
		a.Add(float64(i))
	}
	for i := 0; i < 500; i++ {
		b.Add(float64(i + 1000))
	}
	a.Merge(b)
	if got := a.TotalWeight(); got != 1500 {
		t.Errorf("TotalWeight = %v, want 1500 — a merged digest stands for every sample of both sides", got)
	}
}

func TestMergeStaysInsideTheBound(t *testing.T) {
	const merges = 2000
	dst := New(32)
	done := make(chan int, 1)
	go func() {
		for i := 0; i < merges; i++ {
			src := New(32)
			for j := 0; j < 100; j++ {
				src.Add(float64(i*100 + j))
			}
			dst.Merge(src)
			if dst.Len() > dst.max {
				done <- dst.Len()
				return
			}
		}
		done <- dst.Len()
	}()
	select {
	case got := <-done:
		if got > 32 {
			t.Errorf("Len = %d, want at most 32 — the digest must stay bounded however many shards are merged into it", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d merges did not finish in 3s — a digest that grows makes every merge more expensive than the last", merges)
	}
}

func TestQuantileTracksTheDistribution(t *testing.T) {
	d := New(64)
	for i := 1; i <= 1000; i++ {
		d.Add(float64(i))
	}
	if got := d.Quantile(0.5); math.Abs(got-500) > 100 {
		t.Errorf("Quantile(0.5) = %v, want within 100 of 500", got)
	}
}
