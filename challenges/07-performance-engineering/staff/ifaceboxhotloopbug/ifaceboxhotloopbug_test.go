package ifaceboxhotloopbug

import "testing"

// bigValue sits outside the small-integer box cache and is not a constant, so
// boxing it must allocate.
var bigValue = 1 << 20

func TestAddAccumulates(t *testing.T) {
	a := NewAggregator()
	a.AddAll([]int{1, 2, 3, 4})
	if a.Sum() != 10 {
		t.Errorf("Sum = %d, want 10", a.Sum())
	}
	if a.Count() != 4 {
		t.Errorf("Count = %d, want 4", a.Count())
	}
	if a.Max() != 4 {
		t.Errorf("Max = %d, want 4", a.Max())
	}
}

func TestEmptyAggregator(t *testing.T) {
	a := NewAggregator()
	if a.Sum() != 0 || a.Count() != 0 || a.Max() != 0 {
		t.Errorf("empty aggregator = (%d, %d, %d), want (0, 0, 0)", a.Sum(), a.Count(), a.Max())
	}
}

// This one passes even with the bug present: values below 256 come out of the
// runtime's small-integer box cache, so the boxing costs nothing.
func TestSmallValuesAreAllocationFree(t *testing.T) {
	a := NewAggregator()
	for i := 0; i < 100; i++ {
		a.Add(i)
	}
	avg := testing.AllocsPerRun(200, func() {
		for i := 0; i < 100; i++ {
			a.Add(i)
		}
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun over 100 small values = %v, want 0", avg)
	}
}

func TestHotLoopIsAllocationFree(t *testing.T) {
	a := NewAggregator()
	// Warm up: the aggregator holds no growable memory, but AllocsPerRun
	// should still see the loop at its steady state.
	for i := 0; i < 100; i++ {
		a.Add(i + 1000)
	}
	avg := testing.AllocsPerRun(200, func() {
		for i := 0; i < 100; i++ {
			a.Add(i + 1000)
		}
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun over 100 Add calls = %v, want 0 — each observation is being boxed into an interface value on the heap", avg)
	}
}

func TestSingleAddIsAllocationFree(t *testing.T) {
	a := NewAggregator()
	v := bigValue
	a.Add(v)
	avg := testing.AllocsPerRun(500, func() {
		a.Add(v)
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun over one Add = %v, want 0 — a large int is escaping into an interface", avg)
	}
}

func TestScaleStaysExact(t *testing.T) {
	const n = 100_000
	a := NewAggregator()
	var want int64
	for i := 0; i < n; i++ {
		v := i * 3
		want += int64(v)
		a.Add(v)
	}
	if a.Sum() != want {
		t.Errorf("Sum = %d, want %d", a.Sum(), want)
	}
	if a.Count() != n {
		t.Errorf("Count = %d, want %d", a.Count(), n)
	}
	if a.Max() != int64((n-1)*3) {
		t.Errorf("Max = %d, want %d", a.Max(), int64((n-1)*3))
	}
}
