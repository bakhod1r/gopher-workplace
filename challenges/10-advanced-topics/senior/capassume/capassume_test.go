package capassume

import (
	"reflect"
	"testing"
)

func TestAddReturnsTheExtendedSlice(t *testing.T) {
	got := Add([]int{1, 2}, 3)
	if !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("Add = %v, want [1 2 3]", got)
	}
}

func TestAddDoesNotWriteIntoSpareCapacity(t *testing.T) {
	base := make([]int, 4)
	for i := range base {
		base[i] = 7
	}
	s := base[:2]
	Add(s, 9)
	if base[2] != 7 {
		t.Errorf("base[2] = %d, want 7 — the caller's array must not be written", base[2])
	}
}

func TestAddLeavesAnOverlappingSliceAlone(t *testing.T) {
	base := make([]int, 3, 8)
	other := base[:3]
	Add(base[:1], 42)
	if !reflect.DeepEqual(other, []int{0, 0, 0}) {
		t.Errorf("the overlapping slice became %v, wanted it untouched", other)
	}
}

func TestAddResultIsIndependent(t *testing.T) {
	base := make([]int, 2, 8)
	got := Add(base, 5)
	got[0] = 99
	if base[0] != 0 {
		t.Errorf("base[0] = %d, want 0 — the result must not share the caller's array", base[0])
	}
}

func TestAddEmptyAndNil(t *testing.T) {
	if got := Add(nil, 1); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("Add(nil, 1) = %v, want [1]", got)
	}
	if got := Add([]int{}, 1); !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("Add(empty, 1) = %v, want [1]", got)
	}
}

func TestAddRepeatedCallsFromOneBase(t *testing.T) {
	base := make([]int, 1, 8)
	a := Add(base, 1)
	b := Add(base, 2)
	if a[1] != 1 || b[1] != 2 {
		t.Errorf("got %v and %v, want the two results to be independent", a, b)
	}
}
