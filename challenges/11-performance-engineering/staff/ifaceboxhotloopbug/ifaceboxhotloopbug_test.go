package ifaceboxhotloopbug

import "testing"

func TestSumValues(t *testing.T) {
	if got := Sum([]int64{1, 2, 3}); got != 6 {
		t.Errorf("Sum = %d, want 6", got)
	}
}

func TestSumNegatives(t *testing.T) {
	if got := Sum([]int64{-5, 5, -2}); got != -2 {
		t.Errorf("Sum = %d, want -2", got)
	}
}

func TestSumEmpty(t *testing.T) {
	if got := Sum(nil); got != 0 {
		t.Errorf("Sum = %d, want 0", got)
	}
}

func TestSumLargeValues(t *testing.T) {
	if got := Sum([]int64{1 << 40, 1 << 40}); got != 1<<41 {
		t.Errorf("Sum = %d, want %d", got, int64(1)<<41)
	}
}

func TestSumDoesNotAllocate(t *testing.T) {
	values := make([]int64, 4096)
	for i := range values {
		values[i] = int64(i)
	}
	if got := testing.AllocsPerRun(20, func() { Sum(values) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — the accumulator must not be boxed", got)
	}
}
