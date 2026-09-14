package ringoverwritebug

import (
	"reflect"
	"testing"
)

func TestPushBelowCapacity(t *testing.T) {
	r := New(3)
	r.Push(1)
	r.Push(2)
	if got := r.Slice(); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("Slice = %v, want [1 2]", got)
	}
}

func TestOverwriteSlidesTheWindow(t *testing.T) {
	r := New(3)
	for i := 1; i <= 5; i++ {
		r.Push(i)
	}
	if got := r.Slice(); !reflect.DeepEqual(got, []int{3, 4, 5}) {
		t.Errorf("Slice = %v, want [3 4 5] — the window did not advance past the oldest slot", got)
	}
}

func TestLengthStaysAtCapacity(t *testing.T) {
	r := New(3)
	for i := 0; i < 100; i++ {
		r.Push(i)
	}
	if r.Len() != 3 {
		t.Errorf("Len = %d, want 3", r.Len())
	}
	if got := r.Slice(); !reflect.DeepEqual(got, []int{97, 98, 99}) {
		t.Errorf("Slice = %v, want [97 98 99]", got)
	}
}

func TestCapacityOne(t *testing.T) {
	r := New(1)
	r.Push(1)
	r.Push(2)
	if got := r.Slice(); !reflect.DeepEqual(got, []int{2}) {
		t.Errorf("Slice = %v, want [2]", got)
	}
}

func TestSumTracksTheWindow(t *testing.T) {
	r := New(3)
	for i := 1; i <= 5; i++ {
		r.Push(i)
	}
	if got := r.Sum(); got != 12 {
		t.Errorf("Sum = %d, want 12 (3+4+5)", got)
	}
}

func TestEmptyRing(t *testing.T) {
	r := New(3)
	if got := r.Slice(); len(got) != 0 {
		t.Errorf("Slice = %v, want empty", got)
	}
	if r.Sum() != 0 {
		t.Errorf("Sum = %d, want 0", r.Sum())
	}
}
