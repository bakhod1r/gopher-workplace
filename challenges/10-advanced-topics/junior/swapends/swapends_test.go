package swapends

import (
	"testing"
	"unsafe"
)

func TestSwapEnds(t *testing.T) {
	got := SwapEnds([]int{1, 2, 3})
	want := []int{3, 2, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
		}
	}
	got = SwapEnds([]int{1, 2})
	if got[0] != 2 || got[1] != 1 {
		t.Errorf("SwapEnds([1 2]) = %v, want [2 1]", got)
	}
}

func TestSwapEndsShort(t *testing.T) {
	if got := SwapEnds([]int{7}); len(got) != 1 || got[0] != 7 {
		t.Errorf("SwapEnds([7]) = %v, want [7]", got)
	}
	if got := SwapEnds(nil); len(got) != 0 {
		t.Errorf("SwapEnds(nil) = %v, want empty", got)
	}
}

func TestSwapEndsInPlace(t *testing.T) {
	a := []int{1, 2, 3}
	got := SwapEnds(a)
	if unsafe.SliceData(got) != unsafe.SliceData(a) {
		t.Fatal("a new array was allocated; swap in place")
	}
	if a[0] != 3 {
		t.Error("the caller's slice must see the swap")
	}
}

func TestSwapEndsNoAlloc(t *testing.T) {
	a := []int{1, 2, 3, 4}
	if n := testing.AllocsPerRun(200, func() { SwapEnds(a) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
