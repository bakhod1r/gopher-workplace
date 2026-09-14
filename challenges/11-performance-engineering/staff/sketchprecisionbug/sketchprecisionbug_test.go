package sketchprecisionbug

import (
	"errors"
	"strconv"
	"testing"
	"time"
)

func TestEstimateNeverUndercountsASingleSketch(t *testing.T) {
	s := New(512)
	s.Add("alloc", 3)
	s.Add("alloc", 4)
	if got := s.Estimate("alloc"); got < 7 {
		t.Errorf("Estimate = %d, want at least 7", got)
	}
}

func TestMergeAddsTheCountsOfBothSketches(t *testing.T) {
	a, b := New(512), New(512)
	a.Add("gc", 5)
	b.Add("gc", 5)
	if err := a.Merge(b); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if got := a.Estimate("gc"); got < 10 {
		t.Errorf("Estimate after merge = %d, want at least 10 — a merged sketch must not undercount", got)
	}
}

func TestMergeOfDisjointKeysKeepsBoth(t *testing.T) {
	a, b := New(512), New(512)
	a.Add("read", 2)
	b.Add("write", 9)
	if err := a.Merge(b); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if got := a.Estimate("read"); got < 2 {
		t.Errorf("Estimate(read) = %d, want at least 2", got)
	}
	if got := a.Estimate("write"); got < 9 {
		t.Errorf("Estimate(write) = %d, want at least 9", got)
	}
}

func TestMergeRejectsDifferentWidths(t *testing.T) {
	if err := New(64).Merge(New(128)); !errors.Is(err, ErrWidth) {
		t.Errorf("Merge = %v, want ErrWidth", err)
	}
}

func TestMergeKeepsMemoryBounded(t *testing.T) {
	a, b := New(256), New(256)
	for i := 0; i < 50000; i++ {
		k := "sym" + strconv.Itoa(i)
		a.Add(k, 1)
		b.Add(k, 1)
	}
	before := a.Cells()
	if err := a.Merge(b); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if a.Cells() != before || before != depth*256 {
		t.Errorf("Cells = %d, want %d — the sketch is a fixed-size structure", a.Cells(), depth*256)
	}
	if got := testing.AllocsPerRun(100, func() { a.Add("sym1", 1) }); got != 0 {
		t.Errorf("AllocsPerRun(Add) = %v, want 0", got)
	}
}

func TestMergedShardsMatchDirectCounting(t *testing.T) {
	// The same stream counted in four shards and merged must be at least as
	// large as the true count for every key.
	const shards, keys, hits = 4, 20000, 3
	done := make(chan *Sketch, 1)
	go func() {
		total := New(4096)
		for sh := 0; sh < shards; sh++ {
			part := New(4096)
			for i := 0; i < keys; i++ {
				part.Add("sym"+strconv.Itoa(i), hits)
			}
			if err := total.Merge(part); err != nil {
				panic(err)
			}
		}
		done <- total
	}()
	select {
	case total := <-done:
		want := uint32(shards * hits)
		for i := 0; i < keys; i += 997 {
			k := "sym" + strconv.Itoa(i)
			if got := total.Estimate(k); got < want {
				t.Fatalf("Estimate(%s) = %d, want at least %d — merging shards must not lose counts", k, got, want)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("merging %d shards of %d keys did not finish in 3s", shards, keys)
	}
}
