package structview

import (
	"testing"
	"unsafe"
)

func TestCounterAddress(t *testing.T) {
	var r Record
	if got, want := Counter(&r), &r.N; got != want {
		t.Fatalf("Counter = %p, want %p (offset %d, not %d)",
			got, want, unsafe.Offsetof(Record{}.N), unsafe.Sizeof(Record{}.Tag))
	}
}

func TestCounterWritesThrough(t *testing.T) {
	var r Record
	*Counter(&r) = 5
	if r.N != 5 {
		t.Errorf("r.N = %d, want 5", r.N)
	}
	r.N = 9
	if got := *Counter(&r); got != 9 {
		t.Errorf("*Counter = %d, want 9", got)
	}
}

func TestCounterLeavesNeighboursAlone(t *testing.T) {
	r := Record{Tag: 3, Name: "keep"}
	*Counter(&r) = 0xFFFFFFFFFFFFFFFF
	if r.Tag != 3 {
		t.Errorf("r.Tag = %d, want 3: the write spilled backwards", r.Tag)
	}
	if r.Name != "keep" {
		t.Errorf("r.Name = %q, want keep: the write spilled forwards", r.Name)
	}
}

func TestCounterNoAlloc(t *testing.T) {
	var r Record
	if n := testing.AllocsPerRun(200, func() { _ = Counter(&r) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
