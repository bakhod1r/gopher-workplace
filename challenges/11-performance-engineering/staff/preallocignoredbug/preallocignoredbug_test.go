package preallocignoredbug

import (
	"reflect"
	"strconv"
	"testing"
)

func fixture(n int) []Entry {
	es := make([]Entry, n)
	for i := range es {
		es[i] = Entry{Name: strconv.Itoa(i), Value: int64(i)}
	}
	return es
}

func TestNamesInOrder(t *testing.T) {
	got := Names([]Entry{{"a", 1}, {"b", 2}})
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Names = %v, want %v — no empty names in front", got, want)
	}
}

func TestNamesLength(t *testing.T) {
	if got := len(Names(fixture(100))); got != 100 {
		t.Errorf("len = %d, want 100", got)
	}
}

func TestNamesEmpty(t *testing.T) {
	got := Names(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Names = %v, want empty non-nil slice", got)
	}
}

func TestNamesAllocatesOnce(t *testing.T) {
	es := fixture(4096)
	if got := testing.AllocsPerRun(20, func() { Names(es) }); got > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1 — the slice must not grow past its preallocation", got)
	}
}

func TestNamesDoesNotOverAllocate(t *testing.T) {
	es := fixture(1000)
	out := Names(es)
	if cap(out) > 2*len(es) {
		t.Errorf("cap = %d for %d entries — the result must not be sized far beyond its contents", cap(out), len(es))
	}
}
