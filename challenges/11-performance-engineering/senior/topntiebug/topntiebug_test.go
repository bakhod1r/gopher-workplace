package topntiebug

import (
	"reflect"
	"testing"
)

func TestTopNOrdersByValue(t *testing.T) {
	got := TopN(map[string]int64{"a": 3, "b": 9, "c": 1}, 2)
	want := []Entry{{"b", 9}, {"a", 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopN = %v, want %v", got, want)
	}
}

func TestTopNTiesBreakByName(t *testing.T) {
	got := TopN(map[string]int64{"z": 5, "a": 5, "m": 5}, 3)
	want := []Entry{{"a", 5}, {"m", 5}, {"z", 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopN = %v, want %v", got, want)
	}
}

func TestTopNIsDeterministic(t *testing.T) {
	flat := map[string]int64{}
	for i := 0; i < 20; i++ {
		flat[string(rune('a'+i))] = 2
	}
	first := TopN(flat, 5)
	for i := 0; i < 200; i++ {
		if got := TopN(flat, 5); !reflect.DeepEqual(got, first) {
			t.Fatalf("TopN changed between runs:\n%v\n%v\nmap iteration order must not reach the output", first, got)
		}
	}
}

func TestTopNTruncation(t *testing.T) {
	got := TopN(map[string]int64{"a": 1}, 10)
	if !reflect.DeepEqual(got, []Entry{{"a", 1}}) {
		t.Errorf("TopN = %v, want [{a 1}]", got)
	}
	for _, n := range []int{0, -1} {
		if got := TopN(map[string]int64{"a": 1}, n); got == nil || len(got) != 0 {
			t.Errorf("TopN(_, %d) = %v, want empty non-nil slice", n, got)
		}
	}
}
