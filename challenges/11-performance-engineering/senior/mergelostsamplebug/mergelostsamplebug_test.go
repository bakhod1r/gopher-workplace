package mergelostsamplebug

import (
	"reflect"
	"testing"
)

func TestMergeSumsAcrossProfiles(t *testing.T) {
	got := Merge([][]Entry{{{"a", 1}}, {{"a", 2}}})
	if !reflect.DeepEqual(got, []Entry{{"a", 3}}) {
		t.Errorf("Merge = %v, want [{a 3}] — a symbol seen twice carries both values", got)
	}
}

func TestMergeSumsWithinOneProfile(t *testing.T) {
	got := Merge([][]Entry{{{"a", 1}, {"a", 4}}})
	if !reflect.DeepEqual(got, []Entry{{"a", 5}}) {
		t.Errorf("Merge = %v, want [{a 5}]", got)
	}
}

func TestMergeKeepsDistinctSymbols(t *testing.T) {
	got := Merge([][]Entry{{{"a", 1}, {"b", 2}}, {{"b", 3}}})
	want := []Entry{{"b", 5}, {"a", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}
}

func TestMergeSingleProfileUnchanged(t *testing.T) {
	got := Merge([][]Entry{{{"a", 3}, {"b", 1}}})
	want := []Entry{{"a", 3}, {"b", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}
}

func TestMergeEmpty(t *testing.T) {
	got := Merge(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Merge = %v, want empty non-nil slice", got)
	}
}
