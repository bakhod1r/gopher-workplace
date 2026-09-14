package iterpullclosebug

import (
	"iter"
	"runtime"
	"slices"
	"testing"
	"time"
)

var sink int

// take collects at most n values from seq, stopping the sequence afterwards.
func take(seq iter.Seq[int], n int) []int {
	out := []int{}
	for v := range seq {
		if len(out) == n {
			break
		}
		out = append(out, v)
	}
	return out
}

// settle waits until the goroutine count stops falling, or the deadline passes.
// It never blocks for longer than the deadline, so a leak fails the test instead
// of hanging it.
func settle(deadline time.Duration) int {
	runtime.GC()
	end := time.Now().Add(deadline)
	last := runtime.NumGoroutine()
	for time.Now().Before(end) {
		time.Sleep(2 * time.Millisecond)
		n := runtime.NumGoroutine()
		if n >= last {
			return n
		}
		last = n
	}
	return runtime.NumGoroutine()
}

func TestMergeFinite(t *testing.T) {
	got := take(Merge(Of(1, 4, 5), Of(2, 3, 6)), 10)
	want := []int{1, 2, 3, 4, 5, 6}
	if !slices.Equal(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}
}

func TestMergeEmptySides(t *testing.T) {
	if got := take(Merge(Of(), Of(2, 3)), 10); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("Merge(empty, 2 3) = %v, want [2 3]", got)
	}
	if got := take(Merge(Of(1), Of()), 10); !slices.Equal(got, []int{1}) {
		t.Errorf("Merge(1, empty) = %v, want [1]", got)
	}
	if got := take(Merge(Of(), Of()), 10); len(got) != 0 {
		t.Errorf("Merge(empty, empty) = %v, want no values", got)
	}
}

func TestMergeEndlessSources(t *testing.T) {
	got := take(Merge(Counter(0, 2), Counter(1, 2)), 6)
	want := []int{0, 1, 2, 3, 4, 5}
	if !slices.Equal(got, want) {
		t.Errorf("Merge(evens, odds) first 6 = %v, want %v", got, want)
	}
}

func TestMergeIsRestartable(t *testing.T) {
	seq := Merge(Of(1, 3), Of(2, 4))
	first := take(seq, 10)
	second := take(seq, 10)
	if !slices.Equal(first, second) {
		t.Errorf("ranged the same merge twice: %v then %v, want the same values", first, second)
	}
}

// TestMergeStopsBothSourcesEarly is the dial: each early stop must leave zero
// goroutines behind, so 500 stopped merges cost the same as none.
func TestMergeStopsBothSourcesEarly(t *testing.T) {
	base := settle(time.Second)

	const rounds = 500
	for range rounds {
		for v := range Merge(Counter(0, 2), Counter(1, 2)) {
			sink = v
			break
		}
	}

	got := settle(2 * time.Second)
	if leaked := got - base; leaked > 20 {
		t.Errorf("%d merges that stopped after one value left %d goroutines behind (%d -> %d), want at most 20: every iter.Pull needs its stop called on every path out",
			rounds, leaked, base, got)
	}
}

// TestMergeStopsTheSecondSourceToo pins the leak to one specific side, so a fix
// that only closes the first pull still fails.
func TestMergeStopsTheSecondSourceToo(t *testing.T) {
	base := settle(time.Second)

	const rounds = 500
	for range rounds {
		// Of() finishes on its own, so the first pull cannot leak; only the
		// endless second source can.
		for v := range Merge(Of(), Counter(1, 2)) {
			sink = v
			break
		}
	}

	got := settle(2 * time.Second)
	if leaked := got - base; leaked > 20 {
		t.Errorf("%d merges of a finished sequence with an endless one left %d goroutines behind (%d -> %d), want at most 20: the second pull is never stopped",
			rounds, leaked, base, got)
	}
}

func BenchmarkMergeFirstValue(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for v := range Merge(Counter(0, 2), Counter(1, 2)) {
			sink = v
			break
		}
	}
}
