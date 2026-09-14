package ringwrite

import "testing"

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

func TestRingFills(t *testing.T) {
	r := NewRing(3)
	r.Write(1)
	if !eq(r.Items(), []int{1}) {
		t.Errorf("Items = %v, want [1]", r.Items())
	}
	r.Write(2)
	r.Write(3)
	if !eq(r.Items(), []int{1, 2, 3}) {
		t.Errorf("Items = %v, want [1 2 3]", r.Items())
	}
}

func TestRingOverwrites(t *testing.T) {
	r := NewRing(3)
	for i := 1; i <= 5; i++ {
		r.Write(i)
	}
	if !eq(r.Items(), []int{3, 4, 5}) {
		t.Errorf("Items = %v, want [3 4 5]: oldest first", r.Items())
	}
	for i := 6; i <= 100; i++ {
		r.Write(i)
	}
	if !eq(r.Items(), []int{98, 99, 100}) {
		t.Errorf("Items = %v, want [98 99 100]", r.Items())
	}
}

func TestRingSizeOne(t *testing.T) {
	r := NewRing(1)
	r.Write(1)
	r.Write(2)
	if !eq(r.Items(), []int{2}) {
		t.Errorf("Items = %v, want [2]", r.Items())
	}
	if r := NewRing(0); len(r.buf) != 1 {
		t.Errorf("NewRing(0) buffer len = %d, want 1", len(r.buf))
	}
}

func TestRingWriteNeverGrows(t *testing.T) {
	r := NewRing(8)
	before := cap(r.buf)
	n := testing.AllocsPerRun(1000, func() { r.Write(1) })
	if n != 0 {
		t.Errorf("allocs = %v, want 0: Write must not allocate", n)
	}
	if cap(r.buf) != before {
		t.Errorf("cap = %d, want %d: the buffer must not grow", cap(r.buf), before)
	}
}
