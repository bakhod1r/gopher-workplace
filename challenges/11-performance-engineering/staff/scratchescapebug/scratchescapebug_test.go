package scratchescapebug

import "testing"

func TestEncode(t *testing.T) {
	e := NewEncoder()
	if got := e.Encode(42); got != "42" {
		t.Errorf("Encode(42) = %q, want %q", got, "42")
	}
	if got := e.Encode(-7); got != "-7" {
		t.Errorf("Encode(-7) = %q, want %q", got, "-7")
	}
}

func TestLast(t *testing.T) {
	e := NewEncoder()
	e.Encode(9)
	e.Encode(1234567)
	if got := e.Last(); got != "1234567" {
		t.Errorf("Last = %q, want %q", got, "1234567")
	}
}

func TestCount(t *testing.T) {
	e := NewEncoder()
	e.EncodeAll([]int{1, 2, 3})
	if got := e.Count(); got != 3 {
		t.Errorf("Count = %d, want 3", got)
	}
}

func TestEncodeAll(t *testing.T) {
	e := NewEncoder()
	got := e.EncodeAll([]int{1, 22, 333})
	want := []string{"1", "22", "333"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("EncodeAll = %v, want %v", got, want)
		}
	}
}

// Staff dial: the only allocation Encode is allowed is the result string. The
// scratch array must stay on the stack, which it can only do if nothing that
// outlives the call points into it.
func TestEncodeAllocatesOnlyTheResultString(t *testing.T) {
	e := NewEncoder()
	// Warm up so the remembered-value buffer is at its steady-state size.
	for i := 0; i < 100; i++ {
		e.Encode(i)
	}

	avg := testing.AllocsPerRun(200, func() { e.Encode(1234567) })
	if avg > 1 {
		t.Errorf("AllocsPerRun = %v, want 1 — the scratch array escaped to the heap, so every call allocates it", avg)
	}
}

func TestLastIsStillCorrectAtVolume(t *testing.T) {
	e := NewEncoder()
	for i := 0; i < 10000; i++ {
		e.Encode(i)
	}
	if got := e.Last(); got != "9999" {
		t.Errorf("Last = %q, want %q", got, "9999")
	}
	if e.Count() != 10000 {
		t.Errorf("Count = %d, want 10000", e.Count())
	}
}
