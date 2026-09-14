package histmergewidthbug

import (
	"errors"
	"reflect"
	"testing"
)

func TestMergeRejectsDifferentWidths(t *testing.T) {
	_, err := Merge(Hist{10, []int{1, 2}}, Hist{100, []int{3, 4}})
	if !errors.Is(err, ErrWidth) {
		t.Errorf("err = %v, want ErrWidth — buckets of different widths are not comparable", err)
	}
}

func TestMergeAcceptsDifferentLengths(t *testing.T) {
	got, err := Merge(Hist{10, []int{1, 2}}, Hist{10, []int{3}})
	if err != nil {
		t.Fatalf("unexpected error: %v — a shorter histogram is zero-padded, not a mismatch", err)
	}
	want := Hist{10, []int{4, 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}
}

func TestMergeEqualLayouts(t *testing.T) {
	got, err := Merge(Hist{5, []int{1, 1}}, Hist{5, []int{2, 3}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, Hist{5, []int{3, 4}}) {
		t.Errorf("Merge = %v, want {5 [3 4]}", got)
	}
}

func TestMergeDoesNotModifyInputs(t *testing.T) {
	a := Hist{10, []int{1}}
	b := Hist{10, []int{2}}
	if _, err := Merge(a, b); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Counts[0] != 1 || b.Counts[0] != 2 {
		t.Errorf("inputs mutated: a=%v b=%v", a.Counts, b.Counts)
	}
}

func TestMergeEmpty(t *testing.T) {
	got, err := Merge(Hist{10, nil}, Hist{10, nil})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Width != 10 || len(got.Counts) != 0 {
		t.Errorf("Merge = %v, want {10 []}", got)
	}
}
