package itermap

import (
	"slices"
	"testing"
)

func TestSortedKeysOrder(t *testing.T) {
	m := map[string]int{"pear": 1, "apple": 2, "fig": 3, "banana": 4}
	var got []string
	for k := range SortedKeys(m) {
		got = append(got, k)
	}
	want := []string{"apple", "banana", "fig", "pear"}
	if !slices.Equal(got, want) {
		t.Errorf("SortedKeys yielded %v, want %v", got, want)
	}
}

func TestSortedKeysOrderIsStable(t *testing.T) {
	m := map[string]int{"c": 1, "a": 2, "b": 3, "d": 4, "e": 5, "f": 6, "g": 7, "h": 8}
	want := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	for range 20 {
		var got []string
		for k := range SortedKeys(m) {
			got = append(got, k)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("SortedKeys yielded %v, want %v every time (map order is randomised)", got, want)
		}
	}
}

func TestSortedKeysEmpty(t *testing.T) {
	n := 0
	for range SortedKeys(nil) {
		n++
	}
	if n != 0 {
		t.Errorf("SortedKeys(nil) yielded %d keys, want 0", n)
	}
}

func TestSortedPairs(t *testing.T) {
	m := map[string]int{"b": 20, "a": 10, "c": 30}
	var keys []string
	var vals []int
	for k, v := range Sorted(m) {
		keys = append(keys, k)
		vals = append(vals, v)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
	if want := []int{10, 20, 30}; !slices.Equal(vals, want) {
		t.Errorf("values = %v, want %v (each value must match its own key)", vals, want)
	}
}

func TestSortedIsRestartable(t *testing.T) {
	seq := Sorted(map[string]int{"a": 1, "b": 2})

	first, second := 0, 0
	for range seq {
		first++
	}
	for range seq {
		second++
	}
	if first != 2 || second != 2 {
		t.Errorf("ranged the same sequence twice: %d then %d pairs, want 2 then 2", first, second)
	}
}

func TestTotal(t *testing.T) {
	if got := Total(Sorted(map[string]int{"a": 2, "b": 3, "c": 5})); got != 10 {
		t.Errorf("Total = %d, want 10", got)
	}
}

func TestTotalEmpty(t *testing.T) {
	if got := Total(Sorted(nil)); got != 0 {
		t.Errorf("Total of an empty sequence = %d, want 0", got)
	}
}
