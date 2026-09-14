package iterslice

import (
	"slices"
	"testing"
)

func TestValuesInOrder(t *testing.T) {
	var got []int
	for v := range Values([]int{3, 1, 2}) {
		got = append(got, v)
	}
	if want := []int{3, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("Values yielded %v, want %v", got, want)
	}
}

func TestValuesEmpty(t *testing.T) {
	n := 0
	for range Values(nil) {
		n++
	}
	if n != 0 {
		t.Errorf("Values(nil) yielded %d values, want 0", n)
	}
}

func TestValuesIsRestartable(t *testing.T) {
	seq := Values([]int{1, 2, 3})

	first := 0
	for range seq {
		first++
	}
	second := 0
	for range seq {
		second++
	}
	if first != 3 || second != 3 {
		t.Errorf("ranged the same sequence twice: %d then %d values, want 3 then 3", first, second)
	}
}

func TestIndexedPairs(t *testing.T) {
	var idx, vals []int
	for i, v := range Indexed([]int{7, 8, 9}) {
		idx = append(idx, i)
		vals = append(vals, v)
	}
	if want := []int{0, 1, 2}; !slices.Equal(idx, want) {
		t.Errorf("indices = %v, want %v", idx, want)
	}
	if want := []int{7, 8, 9}; !slices.Equal(vals, want) {
		t.Errorf("values = %v, want %v", vals, want)
	}
}

func TestCollect(t *testing.T) {
	got := Collect(Values([]int{5, 4}))
	if want := []int{5, 4}; !slices.Equal(got, want) {
		t.Errorf("Collect = %v, want %v", got, want)
	}
}

func TestCollectEmptyIsNonNil(t *testing.T) {
	got := Collect(Values(nil))
	if got == nil {
		t.Fatal("Collect of an empty sequence returned nil, want an empty non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("Collect = %v, want an empty slice", got)
	}
}

func TestCollectDoesNotAliasTheSource(t *testing.T) {
	src := []int{1, 2, 3}
	got := Collect(Values(src))
	src[0] = 99
	if got[0] != 1 {
		t.Errorf("Collect result changed to %v when the source was mutated; it must be a fresh slice", got)
	}
}
