package sharedarray

import "testing"

func TestOverlapAdjacentRangesDoNot(t *testing.T) {
	base := make([]int, 4)
	if Overlap(base[0:2], base[2:4]) {
		t.Error("Overlap = true for adjacent ranges, want false")
	}
}

func TestOverlapIntersectingRanges(t *testing.T) {
	base := make([]int, 4)
	if !Overlap(base[0:2], base[1:3]) {
		t.Error("Overlap = false for intersecting ranges, want true")
	}
	if !Overlap(base[1:3], base[0:2]) {
		t.Error("Overlap is not symmetric")
	}
}

func TestOverlapContainedRange(t *testing.T) {
	base := make([]int, 8)
	if !Overlap(base, base[3:5]) {
		t.Error("Overlap = false for a contained range, want true")
	}
}

func TestOverlapSeparateArrays(t *testing.T) {
	a := make([]int, 4)
	b := make([]int, 4)
	if Overlap(a, b) {
		t.Error("Overlap = true for two separate allocations, want false")
	}
	c := append([]int(nil), a...)
	if Overlap(a, c) {
		t.Error("a copy overlapped its source, want false")
	}
}

func TestOverlapAgreesWithObservedWrites(t *testing.T) {
	base := make([]int, 4)
	for _, c := range []struct{ x, y []int }{
		{base[0:2], base[1:3]},
		{base[0:2], base[2:4]},
		{base[0:4], base[3:4]},
	} {
		clear(base)
		c.y[0] = 9
		observed := false
		for _, v := range c.x {
			if v == 9 {
				observed = true
			}
		}
		if got := Overlap(c.x, c.y); got != observed {
			t.Errorf("Overlap = %t but a write through one was%s visible through the other", got, map[bool]string{true: "", false: " not"}[observed])
		}
	}
}

func TestOverlapEmptyAndNil(t *testing.T) {
	base := make([]int, 4)
	if Overlap(nil, nil) || Overlap(base, nil) || Overlap(base[0:0], base) {
		t.Error("an empty slice overlapped something, want false")
	}
}
