package filterinplacebug

import (
	"reflect"
	"testing"
)

func TestFilterDropsSmallRows(t *testing.T) {
	in := []Entry{{"a", 50}, {"b", 1}, {"c", 20}}
	got := Filter(in, 100, 5)
	want := []Entry{{"a", 50}, {"c", 20}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Filter = %v, want %v", got, want)
	}
}

func TestFilterLeavesTheInputIntact(t *testing.T) {
	in := []Entry{{"a", 50}, {"b", 1}, {"c", 20}}
	before := append([]Entry(nil), in...)
	Filter(in, 100, 5)
	if !reflect.DeepEqual(in, before) {
		t.Errorf("input was modified: %v, want %v — the caller still needs the full profile", in, before)
	}
}

func TestFilterResultIsIndependentOfTheInput(t *testing.T) {
	in := []Entry{{"a", 50}, {"b", 1}, {"c", 20}}
	got := Filter(in, 100, 5)
	got[0] = Entry{"overwritten", 0}
	if in[0] != (Entry{"a", 50}) {
		t.Errorf("writing to the result changed the input: %v", in)
	}
}

func TestTwoFiltersOverTheSameProfile(t *testing.T) {
	in := []Entry{{"a", 50}, {"b", 1}, {"c", 20}}
	strict := Filter(in, 100, 25)
	loose := Filter(in, 100, 5)
	if !reflect.DeepEqual(strict, []Entry{{"a", 50}}) {
		t.Errorf("strict = %v, want [{a 50}]", strict)
	}
	if !reflect.DeepEqual(loose, []Entry{{"a", 50}, {"c", 20}}) {
		t.Errorf("loose = %v, want [{a 50} {c 20}] — the second filter must see the original profile", loose)
	}
}

func TestFilterKeepsExactThresholdAndOrder(t *testing.T) {
	in := []Entry{{"c", 30}, {"a", 40}, {"b", 30}}
	got := Filter(in, 100, 30)
	if !reflect.DeepEqual(got, in) {
		t.Errorf("Filter = %v, want %v", got, in)
	}
}

func TestFilterNonPositiveTotal(t *testing.T) {
	got := Filter([]Entry{{"a", 50}}, 0, 5)
	if got == nil || len(got) != 0 {
		t.Errorf("Filter = %v, want empty non-nil slice", got)
	}
}
