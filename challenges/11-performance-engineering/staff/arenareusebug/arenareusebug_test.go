package arenareusebug

import "testing"

func TestAllocHandsOutTheRequestedSize(t *testing.T) {
	a := NewArena(32)
	r := a.Alloc(5)
	if len(r) != 5 {
		t.Errorf("len = %d, want 5", len(r))
	}
	if a.Used() != 5 {
		t.Errorf("Used = %d, want 5", a.Used())
	}
}

func TestAllocRefusesWhenFull(t *testing.T) {
	a := NewArena(4)
	if r := a.Alloc(5); r != nil {
		t.Errorf("Alloc = %v, want nil", r)
	}
}

func TestAllocZeroBytes(t *testing.T) {
	a := NewArena(4)
	if r := a.Alloc(0); len(r) != 0 {
		t.Errorf("len = %d, want 0", len(r))
	}
}

func TestGrowingARegionLeavesItsNeighbourAlone(t *testing.T) {
	a := NewArena(64)
	first := a.Alloc(4)
	second := a.Alloc(4)
	copy(second, "keep")
	first = append(first, "stomp"...)
	if string(second) != "keep" {
		t.Errorf("second region = %q, want \"keep\" — growing a region must not reach into the next one", second)
	}
	if len(first) != 9 {
		t.Errorf("len(first) = %d, want 9", len(first))
	}
}

func TestResetReusesTheBlock(t *testing.T) {
	a := NewArena(16)
	r := a.Alloc(16)
	copy(r, "0123456789abcdef")
	a.Reset()
	again := a.Alloc(16)
	if a.Used() != 16 {
		t.Errorf("Used = %d, want 16", a.Used())
	}
	for i, b := range again {
		if b != 0 {
			t.Errorf("byte %d = %d, want 0 — a reset block is handed back zeroed", i, b)
			break
		}
	}
}

func TestAllocDoesNotAllocate(t *testing.T) {
	a := NewArena(1 << 20)
	if got := testing.AllocsPerRun(100, func() {
		a.Reset()
		for i := 0; i < 16; i++ {
			_ = a.Alloc(64)
		}
	}); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — carving a region out of the block must not touch the heap", got)
	}
}
