package arenareusebug

import "testing"

func TestAllocHandsOutTheRequestedSize(t *testing.T) {
	a := NewArena(64)
	b := a.Alloc(10)
	if len(b) != 10 {
		t.Errorf("len(Alloc(10)) = %d, want 10", len(b))
	}
	if a.Chunks() != 1 {
		t.Errorf("Chunks = %d, want 1", a.Chunks())
	}
}

func TestAllocOpensANewChunkWhenFull(t *testing.T) {
	a := NewArena(64)
	a.Alloc(64)
	a.Alloc(1)
	if a.Chunks() != 2 {
		t.Errorf("Chunks = %d, want 2", a.Chunks())
	}
}

func TestAllocSlicesDoNotOverlap(t *testing.T) {
	a := NewArena(1024)
	x := a.Alloc(8)
	y := a.Alloc(8)
	for i := range x {
		x[i] = 1
	}
	for i := range y {
		y[i] = 2
	}
	for i, v := range x {
		if v != 1 {
			t.Errorf("x[%d] = %d, want 1 — two live allocations overlap", i, v)
		}
	}
}

func TestResetKeepsTheChunks(t *testing.T) {
	a := NewArena(256)
	a.Alloc(256)
	a.Alloc(256)
	before := a.Bytes()
	a.Reset()
	if a.Chunks() != 2 {
		t.Errorf("Chunks after Reset = %d, want 2 — Reset dropped the chunk list instead of rewinding", a.Chunks())
	}
	if a.Bytes() != before {
		t.Errorf("Bytes after Reset = %d, want %d — the arena gave its memory back", a.Bytes(), before)
	}
}

func TestReusedRoundsAreAllocationFree(t *testing.T) {
	a := NewArena(4096)
	// Warm the arena so the chunks a round needs already exist.
	for i := 0; i < 5; i++ {
		a.Round(64, 128)
	}
	warm := a.Chunks()
	avg := testing.AllocsPerRun(200, func() {
		a.Round(64, 128)
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — every round is allocating its chunks again", avg)
	}
	if a.Chunks() != warm {
		t.Errorf("Chunks = %d, want %d — the arena grew across identical rounds", a.Chunks(), warm)
	}
}

func TestManyResetCyclesDoNotGrowTheArena(t *testing.T) {
	const rounds = 100_000
	a := NewArena(4096)
	a.Round(32, 64)
	steady := a.ChunksAllocated()
	for i := 0; i < rounds; i++ {
		if got := len(a.Round(32, 64)); got != 64 {
			t.Fatalf("round %d handed back %d bytes, want 64", i, got)
		}
	}
	if a.ChunksAllocated() != steady {
		t.Errorf("ChunksAllocated after %d identical rounds = %d, want the steady %d — every round is buying new memory", rounds, a.ChunksAllocated(), steady)
	}
}
