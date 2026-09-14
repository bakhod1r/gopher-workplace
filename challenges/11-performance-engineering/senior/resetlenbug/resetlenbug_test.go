package resetlenbug

import "testing"

func TestResetEmptiesTheRecord(t *testing.T) {
	e := NewEncoder()
	e.AppendInt(42)
	e.Reset()
	if e.Len() != 0 {
		t.Errorf("Len after Reset = %d, want 0", e.Len())
	}
	e.AppendInt(7)
	if got := e.String(); got != "7" {
		t.Errorf("String = %q, want %q", got, "7")
	}
}

func TestResetKeepsCapacity(t *testing.T) {
	e := NewEncoder()
	e.AppendInt(42)
	e.Reset()
	if e.Cap() < 256 {
		t.Errorf("Cap after Reset = %d, want the grown buffer kept (at least 256)", e.Cap())
	}
}

func TestResetKeepsGrownCapacity(t *testing.T) {
	e := NewEncoder()
	for i := 0; i < 1000; i++ {
		e.AppendByte('x')
	}
	grown := e.Cap()
	e.Reset()
	if e.Cap() < grown {
		t.Errorf("Cap after Reset = %d, want at least the grown %d", e.Cap(), grown)
	}
}

func TestEncodingStreamIsAllocationFree(t *testing.T) {
	e := NewEncoder()
	// Warm the buffer to its steady-state size.
	for i := 0; i < 10; i++ {
		e.Reset()
		for j := 0; j < 10; j++ {
			e.AppendInt(j)
			e.AppendByte(',')
		}
	}
	avg := testing.AllocsPerRun(200, func() {
		e.Reset()
		for j := 0; j < 10; j++ {
			e.AppendInt(j)
			e.AppendByte(',')
		}
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — Reset threw the buffer away", avg)
	}
}

func TestFreshEncoder(t *testing.T) {
	e := NewEncoder()
	if e.Len() != 0 {
		t.Errorf("Len = %d, want 0", e.Len())
	}
	if e.String() != "" {
		t.Errorf("String = %q, want empty", e.String())
	}
}
