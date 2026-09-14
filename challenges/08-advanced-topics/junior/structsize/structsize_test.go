package structsize

import (
	"testing"
	"unsafe"
)

func TestSizes(t *testing.T) {
	small, big := Sizes()
	if small != unsafe.Sizeof(Small{}) {
		t.Errorf("small = %d, want %d", small, unsafe.Sizeof(Small{}))
	}
	if big != unsafe.Sizeof(Big{}) {
		t.Errorf("big = %d, want %d", big, unsafe.Sizeof(Big{}))
	}
}

func TestSizesPadding(t *testing.T) {
	small, big := Sizes()
	if small != 2 {
		t.Errorf("small = %d, want 2: two bytes need no padding", small)
	}
	if big <= 9 {
		t.Errorf("big = %d, want more than 9: the uint64 must be aligned", big)
	}
}

func TestSizesNoAlloc(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() { Sizes() }); n != 0 {
		t.Errorf("allocs = %v, want 0: Sizeof is a constant", n)
	}
}
