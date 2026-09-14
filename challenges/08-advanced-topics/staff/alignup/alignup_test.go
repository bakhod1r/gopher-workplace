package alignup

import (
	"testing"
	"unsafe"
)

func TestAlignUp(t *testing.T) {
	cases := []struct {
		n, align, want uintptr
	}{
		{0, 8, 0},
		{1, 8, 8},
		{8, 8, 8},
		{9, 8, 16},
		{7, 1, 7},
		{5, 2, 6},
		{4096, 4096, 4096},
		{4097, 4096, 8192},
	}
	for _, tc := range cases {
		got, ok := AlignUp(tc.n, tc.align)
		if !ok || got != tc.want {
			t.Errorf("AlignUp(%d, %d) = %d, %v, want %d, true", tc.n, tc.align, got, ok, tc.want)
		}
	}
}

func TestAlignUpRejectsNonPowerOfTwo(t *testing.T) {
	for _, a := range []uintptr{0, 3, 5, 6, 7, 9, 12, 100} {
		if _, ok := AlignUp(8, a); ok {
			t.Errorf("AlignUp(8, %d) reported ok, want false", a)
		}
	}
}

func TestAlignUpOverflow(t *testing.T) {
	max := ^uintptr(0)
	if _, ok := AlignUp(max, 8); ok {
		t.Error("AlignUp(max, 8) reported ok, want false: rounding would wrap")
	}
	if _, ok := AlignUp(max-6, 8); ok {
		t.Error("AlignUp(max-6, 8) reported ok, want false")
	}
	if got, ok := AlignUp(max, 1); !ok || got != max {
		t.Errorf("AlignUp(max, 1) = %d, %v, want %d, true", got, ok, max)
	}
}

func TestAlignUpMatchesRealAlignments(t *testing.T) {
	a := unsafe.Alignof(uint64(0))
	got, ok := AlignUp(1, a)
	if !ok || got != a {
		t.Errorf("AlignUp(1, %d) = %d, %v, want %d, true", a, got, ok, a)
	}
}

func TestAlignUpNoAlloc(t *testing.T) {
	if n := testing.AllocsPerRun(500, func() { AlignUp(9, 8) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
