package strategylookupbug

import (
	"slices"
	"strconv"
	"testing"
)

var sink []string

func TestNormaliseCode(t *testing.T) {
	got := Normalise(Record{Kind: "code", Fields: []string{"ab", "cd"}})
	if !slices.Equal(got, []string{"AB", "CD"}) {
		t.Errorf("got %v, want [AB CD]", got)
	}
}

func TestNormaliseEmail(t *testing.T) {
	got := Normalise(Record{Kind: "email", Fields: []string{"A@B.C"}})
	if !slices.Equal(got, []string{"a@b.c"}) {
		t.Errorf("got %v, want [a@b.c]", got)
	}
}

func TestKindIsMatchedLoosely(t *testing.T) {
	got := Normalise(Record{Kind: "  Email  ", Fields: []string{"A@B.C"}})
	if !slices.Equal(got, []string{"a@b.c"}) {
		t.Errorf("got %v, want [a@b.c]: kind is trimmed and case-folded", got)
	}
}

func TestUnknownKindPassesThrough(t *testing.T) {
	got := Normalise(Record{Kind: "nope", Fields: []string{"x", "y"}})
	if !slices.Equal(got, []string{"x", "y"}) {
		t.Errorf("got %v, want [x y]", got)
	}
}

func TestEmptyRecord(t *testing.T) {
	if got := Normalise(Record{Kind: "code"}); len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestNameTrims(t *testing.T) {
	got := Normalise(Record{Kind: "name", Fields: []string{"  Al  ", "Bo"}})
	if !slices.Equal(got, []string{"Al", "Bo"}) {
		t.Errorf("got %v, want [Al Bo]", got)
	}
}

// TestNormaliseAllocationsAreFlat is the graded test: resolving the strategy is a
// per-record job, so its cost must not scale with the number of fields.
func TestNormaliseAllocationsAreFlat(t *testing.T) {
	for _, n := range []int{256, 2048} {
		fields := make([]string, n)
		for i := range fields {
			fields[i] = "field-" + strconv.Itoa(i)
		}
		r := Record{Kind: "  Name  ", Fields: fields}

		got := testing.AllocsPerRun(20, func() { sink = Normalise(r) })
		if got > 2 {
			t.Errorf("%d fields: allocs = %.0f per call, want at most 2: the strategy must be resolved once per record", n, got)
		}
	}
}

func BenchmarkNormalise(b *testing.B) {
	fields := make([]string, 2048)
	for i := range fields {
		fields[i] = "field-" + strconv.Itoa(i)
	}
	r := Record{Kind: "  Name  ", Fields: fields}
	b.ReportAllocs()
	for b.Loop() {
		sink = Normalise(r)
	}
}
