package diffbaselinealiasbug

import (
	"strconv"
	"testing"
	"time"
)

func TestDiffValues(t *testing.T) {
	got := Diff(map[string]int64{"a": 10, "b": 3}, map[string]int64{"a": 14, "c": 5})
	want := map[string]int64{"a": 4, "b": -3, "c": 5}
	if len(got) != len(want) {
		t.Fatalf("Diff = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Diff[%q] = %d, want %d", k, got[k], v)
		}
	}
}

func TestDiffLeavesBaselineIntact(t *testing.T) {
	base := map[string]int64{"a": 10, "b": 3}
	Diff(base, map[string]int64{"a": 14})
	if base["a"] != 10 || base["b"] != 3 || len(base) != 2 {
		t.Errorf("baseline = %v, want map[a:10 b:3] — the baseline must survive the diff", base)
	}
}

func TestDiffAgainstTheSameBaselineTwice(t *testing.T) {
	base := map[string]int64{"a": 10}
	first := Diff(base, map[string]int64{"a": 14})
	second := Diff(base, map[string]int64{"a": 14})
	if first["a"] != 4 || second["a"] != 4 {
		t.Errorf("first = %d, second = %d, want 4 and 4 — a baseline is compared against many captures", first["a"], second["a"])
	}
}

func TestWritingTheDiffDoesNotReachTheBaseline(t *testing.T) {
	base := map[string]int64{"a": 10}
	delta := Diff(base, map[string]int64{"a": 14})
	delta["a"] = 999
	if base["a"] != 10 {
		t.Errorf("baseline a = %d, want 10 — the diff must be its own map", base["a"])
	}
}

func TestDiffOfEmptyProfiles(t *testing.T) {
	got := Diff(map[string]int64{}, map[string]int64{})
	if len(got) != 0 {
		t.Errorf("Diff = %v, want an empty diff", got)
	}
	if n := Regressions(got); n != 0 {
		t.Errorf("Regressions = %d, want 0", n)
	}
}

func TestDiffRepeatsAtScaleWithoutDriftingTheBaseline(t *testing.T) {
	const n = 200000
	base := make(map[string]int64, n)
	after := make(map[string]int64, n)
	for i := 0; i < n; i++ {
		k := "sym" + strconv.Itoa(i)
		base[k] = int64(i)
		after[k] = int64(i) + 1
	}
	done := make(chan int, 1)
	go func() {
		Diff(base, after)
		done <- Regressions(Diff(base, after))
	}()
	select {
	case got := <-done:
		if got != n {
			t.Errorf("Regressions on the second diff = %d, want %d — every capture is compared against the untouched baseline", got, n)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("two diffs of %d symbols did not finish in 3s", n)
	}
}
