package diffsignbug

import (
	"reflect"
	"testing"
)

func TestDiffFlatReportsGrowthAsPositive(t *testing.T) {
	got := DiffFlat(map[string]int64{"a": 10}, map[string]int64{"a": 30})
	want := map[string]int64{"a": 20}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DiffFlat = %v, want %v — a function that got slower must read positive", got, want)
	}
}

func TestDiffFlatReportsShrinkAsNegative(t *testing.T) {
	got := DiffFlat(map[string]int64{"a": 30}, map[string]int64{"a": 10})
	want := map[string]int64{"a": -20}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DiffFlat = %v, want %v", got, want)
	}
}

func TestDiffFlatHandlesMissingFunctions(t *testing.T) {
	got := DiffFlat(map[string]int64{"gone": 7}, map[string]int64{"new": 5})
	want := map[string]int64{"gone": -7, "new": 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DiffFlat = %v, want %v", got, want)
	}
}

func TestDiffFlatUnchangedIsZero(t *testing.T) {
	got := DiffFlat(map[string]int64{"a": 12}, map[string]int64{"a": 12})
	if got["a"] != 0 {
		t.Errorf("DiffFlat[a] = %d, want 0", got["a"])
	}
}

// TestRegressionsPicksTheSlowdown is the one that matters in review: the whole
// point of a diff is naming what got worse.
func TestRegressionsPicksTheSlowdown(t *testing.T) {
	before := map[string]int64{"hot": 100, "cold": 100}
	after := map[string]int64{"hot": 400, "cold": 25}

	got := Regressions(DiffFlat(before, after))
	want := map[string]int64{"hot": 300}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Regressions = %v, want %v — the report is naming the function "+
			"that got faster as the regression", got, want)
	}
}
