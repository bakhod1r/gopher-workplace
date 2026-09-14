package iterresumebug

import (
	"slices"
	"testing"
)

func sample() *Feed {
	f := &Feed{}
	for _, it := range []string{"a", "b", "c", "d"} {
		f.Add(it)
	}
	return f
}

func collect(seq func(func(string) bool)) []string {
	var out []string
	for it := range seq {
		out = append(out, it)
	}
	return out
}

func TestAllYieldsEverythingInOrder(t *testing.T) {
	f := sample()
	got := collect(f.All())
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(got, want) {
		t.Errorf("All yielded %v, want %v", got, want)
	}
}

func TestSameSequenceRangedTwice(t *testing.T) {
	f := sample()
	seq := f.All()

	first := collect(seq)
	second := collect(seq)

	want := []string{"a", "b", "c", "d"}
	if !slices.Equal(first, want) {
		t.Fatalf("first range yielded %v, want %v", first, want)
	}
	if !slices.Equal(second, want) {
		t.Errorf("second range over the same sequence yielded %v, want %v: a sequence must restart, not resume",
			second, want)
	}
}

func TestRangeAfterAnEarlyBreak(t *testing.T) {
	f := sample()
	seq := f.All()

	for range seq {
		break
	}

	got := collect(seq)
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(got, want) {
		t.Errorf("after breaking out of the first range, the next range yielded %v, want %v", got, want)
	}
}

func TestTwoSequencesAreIndependent(t *testing.T) {
	f := sample()
	a, b := f.All(), f.All()

	if n := Count(a); n != 4 {
		t.Fatalf("Count(a) = %d, want 4", n)
	}
	if n := Count(b); n != 4 {
		t.Errorf("Count(b) = %d, want 4: separate sequences must not share traversal state", n)
	}
}

func TestNestedRangesOverOneSequence(t *testing.T) {
	f := sample()
	seq := f.All()

	pairs := 0
	for range seq {
		for range seq {
			pairs++
		}
	}
	if pairs != 16 {
		t.Errorf("nested ranges produced %d pairs, want 16: two ranges over one sequence must not interfere", pairs)
	}
}

func TestContainsLeavesTheSequenceUsable(t *testing.T) {
	f := sample()
	seq := f.All()

	if !Contains(seq, "b") {
		t.Fatal("Contains(seq, \"b\") = false, want true")
	}
	if !Contains(seq, "a") {
		t.Error("a second Contains for the first item = false, want true: the search consumed the sequence")
	}
}

func TestEmptyFeed(t *testing.T) {
	var f Feed
	if n := Count(f.All()); n != 0 {
		t.Errorf("an empty feed yielded %d items, want 0", n)
	}
}

func TestSequenceSeesItemsAddedBeforeItIsRanged(t *testing.T) {
	f := sample()
	seq := f.All()
	f.Add("e")

	if n := Count(seq); n != 5 {
		t.Errorf("Count = %d, want 5: the sequence reads the feed when it is ranged", n)
	}
}
