package topntiebug

import (
	"reflect"
	"testing"
)

func TestTopNOrdersByValue(t *testing.T) {
	got := TopN([]Row{{"a", 1}, {"b", 3}, {"c", 2}}, 2)
	want := []Row{{"b", 3}, {"c", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopN = %v, want %v", got, want)
	}
}

func TestTopNBreaksTiesAlphabetically(t *testing.T) {
	got := TopN([]Row{{"zeta", 5}, {"alpha", 5}}, 2)
	want := []Row{{"alpha", 5}, {"zeta", 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopN = %v, want %v — equal values order by name A to Z", got, want)
	}
}

func TestTopNTieDecidesWhoIsCutOff(t *testing.T) {
	got := TopN([]Row{{"zeta", 5}, {"alpha", 5}, {"mid", 5}}, 1)
	want := []Row{{"alpha", 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopN = %v, want %v — the tie break decides which row survives the cut", got, want)
	}
}

func TestTopNLargerThanInput(t *testing.T) {
	got := TopN([]Row{{"a", 2}, {"b", 1}}, 10)
	want := []Row{{"a", 2}, {"b", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopN = %v, want %v", got, want)
	}
}

func TestTopNDoesNotReorderInput(t *testing.T) {
	in := []Row{{"a", 1}, {"b", 3}}
	TopN(in, 2)
	if !reflect.DeepEqual(in, []Row{{"a", 1}, {"b", 3}}) {
		t.Errorf("input mutated: %v", in)
	}
}

func TestTopNEmpty(t *testing.T) {
	got := TopN([]Row{{"a", 1}}, 0)
	if got == nil || len(got) != 0 {
		t.Errorf("TopN = %v, want empty non-nil slice", got)
	}
}
