package diffsignbug

import (
	"reflect"
	"testing"
)

func TestImprovementIsNegative(t *testing.T) {
	got := Diff(map[string]int64{"a": 10}, map[string]int64{"a": 4})
	want := []Change{{"a", 10, 4, -6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Diff = %v, want %v — getting faster is a negative delta", got, want)
	}
}

func TestRegressionIsPositive(t *testing.T) {
	got := Diff(map[string]int64{"a": 4}, map[string]int64{"a": 10})
	want := []Change{{"a", 4, 10, 6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Diff = %v, want %v — getting slower is a positive delta", got, want)
	}
}

func TestAppearingAndDisappearing(t *testing.T) {
	got := Diff(
		map[string]int64{"gone": 7},
		map[string]int64{"new": 9},
	)
	want := []Change{
		{"new", 0, 9, 9},
		{"gone", 7, 0, -7},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Diff = %v, want %v", got, want)
	}
}

func TestUnchangedRowsAreDropped(t *testing.T) {
	got := Diff(map[string]int64{"a": 5}, map[string]int64{"a": 5})
	if got == nil || len(got) != 0 {
		t.Errorf("Diff = %v, want empty non-nil slice", got)
	}
}

func TestOrderingByMagnitude(t *testing.T) {
	got := Diff(
		map[string]int64{"a": 100, "b": 10, "c": 50},
		map[string]int64{"a": 90, "b": 40, "c": 0},
	)
	names := []string{got[0].Func, got[1].Func, got[2].Func}
	if !reflect.DeepEqual(names, []string{"c", "b", "a"}) {
		t.Errorf("order = %v, want [c b a]", names)
	}
	if got[0].Delta != -50 || got[1].Delta != 30 || got[2].Delta != -10 {
		t.Errorf("deltas = %d, %d, %d, want -50, 30, -10", got[0].Delta, got[1].Delta, got[2].Delta)
	}
}
