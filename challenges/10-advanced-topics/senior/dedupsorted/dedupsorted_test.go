package dedupsorted

import (
	"testing"
	"unsafe"
)

func eq(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestDedup(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 1, 2, 3, 3, 3}, []int{1, 2, 3}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{5, 5, 5}, []int{5}},
		{[]int{7}, []int{7}},
		{nil, nil},
	}
	for _, tc := range cases {
		if got := Dedup(tc.in); !eq(got, tc.want) {
			t.Errorf("Dedup = %v, want %v", got, tc.want)
		}
	}
}

func TestDedupInPlace(t *testing.T) {
	a := []int{1, 1, 2}
	got := Dedup(a)
	if unsafe.SliceData(got) != unsafe.SliceData(a) {
		t.Error("a new array was allocated; compact in place")
	}
	if cap(got) != cap(a) {
		t.Errorf("cap = %d, want %d", cap(got), cap(a))
	}
}

func TestDedupNoAlloc(t *testing.T) {
	src := []int{1, 1, 2, 2, 3, 3, 4, 4, 5, 5}
	buf := make([]int, len(src))
	n := testing.AllocsPerRun(200, func() {
		copy(buf, src)
		Dedup(buf)
	})
	if n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
