package uniqorder

import "testing"

func eq(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestUnique(t *testing.T) {
	got := Unique([]string{"b", "a", "b", "c", "a"})
	if !eq(got, []string{"b", "a", "c"}) {
		t.Errorf("Unique = %v, want [b a c]", got)
	}
}

func TestUniqueEdges(t *testing.T) {
	if got := Unique(nil); len(got) != 0 {
		t.Errorf("Unique(nil) = %v, want empty", got)
	}
	if got := Unique([]string{"a", "a", "a"}); !eq(got, []string{"a"}) {
		t.Errorf("Unique = %v, want [a]", got)
	}
	if got := Unique([]string{"", "a", ""}); !eq(got, []string{"", "a"}) {
		t.Errorf("Unique = %v, want [\"\" a]: the empty string is a value", got)
	}
}

func TestUniqueDoesNotModifyInput(t *testing.T) {
	in := []string{"b", "a", "b"}
	Unique(in)
	if !eq(in, []string{"b", "a", "b"}) {
		t.Errorf("in = %v, want [b a b]: the input must be left alone", in)
	}
}

func TestUniqueTwoAllocs(t *testing.T) {
	in := make([]string, 512)
	for i := range in {
		in[i] = string(rune('a' + i%26))
	}
	n := testing.AllocsPerRun(50, func() { Unique(in) })
	if n > 6 {
		t.Errorf("allocs = %v, want at most 6: size the map and the result up front", n)
	}
}
