package arenaalign

import (
	"testing"
	"unsafe"
)

// offsetOf reports where a carved region starts inside the backing array.
func offsetOf(b *Bump, region []byte) uintptr {
	base := uintptr(unsafe.Pointer(unsafe.SliceData(b.Base())))
	return uintptr(unsafe.Pointer(unsafe.SliceData(region))) - base
}

func TestCarveSequentialRegionsDoNotOverlap(t *testing.T) {
	b := NewBump(64)
	r1, ok := b.Carve(8, 1)
	if !ok || len(r1) != 8 {
		t.Fatalf("Carve(8,1) = %d bytes, %v, want 8, true", len(r1), ok)
	}
	r2, ok := b.Carve(4, 1)
	if !ok || len(r2) != 4 {
		t.Fatalf("Carve(4,1) = %d bytes, %v, want 4, true", len(r2), ok)
	}
	r1[0], r2[0] = 1, 2
	if r1[0] != 1 || r2[0] != 2 {
		t.Error("the regions overlap")
	}
	if cap(r1) != 8 {
		t.Errorf("cap = %d, want 8: a region must not reach past its length", cap(r1))
	}
}

func TestCarveRoundsOffsetUpToAlignment(t *testing.T) {
	cases := []struct {
		lead  int
		n     int
		align uintptr
		want  uintptr
	}{
		{1, 8, 8, 8},
		{3, 4, 4, 4},
		{9, 8, 8, 16},
		{5, 2, 2, 6},
		{8, 8, 8, 8},
	}
	for _, c := range cases {
		b := NewBump(64)
		if _, ok := b.Carve(c.lead, 1); !ok {
			t.Fatalf("the lead region of %d bytes was refused", c.lead)
		}
		r, ok := b.Carve(c.n, c.align)
		if !ok {
			t.Fatalf("Carve(%d, %d) reported false", c.n, c.align)
		}
		if got := offsetOf(b, r); got != c.want {
			t.Errorf("after %d lead bytes, Carve(%d, %d) starts at offset %d, want %d",
				c.lead, c.n, c.align, got, c.want)
		}
	}
}

func TestCarveRegionAddressSatisfiesAlignment(t *testing.T) {
	b := NewBump(128)
	if uintptr(unsafe.Pointer(unsafe.SliceData(b.Base())))%8 != 0 {
		t.Skip("the backing array itself is not 8-byte aligned")
	}
	for _, lead := range []int{1, 2, 3, 5, 7} {
		b.Reset()
		b.Carve(lead, 1)
		r, ok := b.Carve(8, 8)
		if !ok {
			t.Fatalf("Carve(8,8) after %d lead bytes reported false", lead)
		}
		addr := uintptr(unsafe.Pointer(unsafe.SliceData(r)))
		if addr%8 != 0 {
			t.Errorf("after %d lead bytes the region sits at an address that is not 8-byte aligned", lead)
		}
		// A uint64 may be stored only in a region wide enough and aligned.
		if len(r) == 8 && addr%8 == 0 {
			*(*uint64)(unsafe.Pointer(unsafe.SliceData(r))) = 0xDEADBEEF
		}
	}
}

func TestCarvePaddingCountsAgainstTheArena(t *testing.T) {
	b := NewBump(16)
	if _, ok := b.Carve(1, 1); !ok {
		t.Fatal("the first region was refused")
	}
	if _, ok := b.Carve(8, 8); !ok {
		t.Fatal("the aligned region was refused")
	}
	if b.Offset() != 16 {
		t.Errorf("Offset = %d, want 16: the seven padding bytes are consumed too", b.Offset())
	}
	if _, ok := b.Carve(1, 1); ok {
		t.Error("Carve reported true for an exhausted arena")
	}
}

func TestCarveRejectsBadArguments(t *testing.T) {
	b := NewBump(64)
	for _, c := range []struct {
		n     int
		align uintptr
	}{
		{-1, 1}, {8, 0}, {8, 3}, {8, 6}, {65, 1}, {65, 8},
	} {
		if _, ok := b.Carve(c.n, c.align); ok {
			t.Errorf("Carve(%d, %d) reported true, want false", c.n, c.align)
		}
	}
	if b.Offset() != 0 {
		t.Errorf("Offset = %d, want 0: a refused request must consume nothing", b.Offset())
	}
}

// TestCarveAllocatesNothing is the dial: carving is pointer arithmetic over a
// backing array that was allocated once.
func TestCarveAllocatesNothing(t *testing.T) {
	b := NewBump(4096)
	got := testing.AllocsPerRun(200, func() {
		b.Reset()
		for i := 0; i < 128; i++ {
			if _, ok := b.Carve(8, 8); !ok {
				t.Fatal("Carve reported false inside the allocation ceiling")
			}
		}
	})
	if got > 0 {
		t.Errorf("carving allocates %.0f times per run, want 0", got)
	}
}
