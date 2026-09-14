package iterpairs

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

// counting wraps a slice-of-pairs source, recording how many pairs were produced
// and whether the source ran to completion.
type counting struct {
	produced int
	finished bool
}

func (c *counting) seq(pairs [][2]int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for _, p := range pairs {
			c.produced++
			if !yield(p[0], p[1]) {
				return
			}
		}
		c.finished = true
	}
}

func render(seq iter.Seq2[int, int]) []string {
	var out []string
	for a, b := range seq {
		out = append(out, fmt.Sprintf("%d-%d", a, b))
	}
	return out
}

func TestPairsAdjacent(t *testing.T) {
	got := render(Pairs([]int{1, 2, 3, 4}))
	want := []string{"1-2", "2-3", "3-4"}
	if !slices.Equal(got, want) {
		t.Errorf("Pairs yielded %v, want %v", got, want)
	}
}

func TestPairsTooShort(t *testing.T) {
	for _, s := range [][]int{nil, {}, {7}} {
		if n := Count(Pairs(s)); n != 0 {
			t.Errorf("Pairs(%v) yielded %d pairs, want 0", s, n)
		}
	}
}

func TestPairsStopsOnBreak(t *testing.T) {
	seen := 0
	for a, b := range Pairs([]int{1, 2, 3, 4, 5}) {
		seen++
		if a+b > 0 {
			break
		}
	}
	if seen != 1 {
		t.Errorf("the loop body ran %d times after breaking on the first pair, want 1: Pairs must return once yield reports false", seen)
	}
}

func TestPairsIsRestartable(t *testing.T) {
	seq := Pairs([]int{1, 2, 3})
	if a, b := Count(seq), Count(seq); a != 2 || b != 2 {
		t.Errorf("counted %d then %d pairs over the same sequence, want 2 then 2", a, b)
	}
}

func TestLimitTruncates(t *testing.T) {
	got := render(Limit(Pairs([]int{1, 2, 3, 4}), 2))
	want := []string{"1-2", "2-3"}
	if !slices.Equal(got, want) {
		t.Errorf("Limit(..., 2) yielded %v, want %v", got, want)
	}
}

func TestLimitLongerThanSource(t *testing.T) {
	got := render(Limit(Pairs([]int{1, 2, 3}), 10))
	want := []string{"1-2", "2-3"}
	if !slices.Equal(got, want) {
		t.Errorf("Limit(..., 10) yielded %v, want %v", got, want)
	}
}

func TestLimitIsLazy(t *testing.T) {
	c := &counting{}
	src := c.seq([][2]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}})

	got := render(Limit(src, 2))

	if want := []string{"1-2", "3-4"}; !slices.Equal(got, want) {
		t.Fatalf("Limit yielded %v, want %v", got, want)
	}
	if c.produced != 2 {
		t.Errorf("the source produced %d pairs for a limit of 2, want 2: Limit must stop the upstream sequence, not drain it",
			c.produced)
	}
	if c.finished {
		t.Error("the source ran to completion; Limit must report false to it once the limit is reached")
	}
}

func TestLimitZeroNeverStartsTheSource(t *testing.T) {
	c := &counting{}
	src := c.seq([][2]int{{1, 2}, {3, 4}})

	if n := Count(Limit(src, 0)); n != 0 {
		t.Errorf("Limit(..., 0) yielded %d pairs, want 0", n)
	}
	if c.produced != 0 {
		t.Errorf("the source produced %d pairs for a limit of 0, want 0", c.produced)
	}
}

func TestLimitPropagatesAnEarlyBreak(t *testing.T) {
	c := &counting{}
	src := c.seq([][2]int{{1, 2}, {3, 4}, {5, 6}})

	for range Limit(src, 3) {
		break
	}

	if c.produced != 1 {
		t.Errorf("the source produced %d pairs after the consumer broke on the first, want 1: Limit must pass the false back upstream",
			c.produced)
	}
}

func TestCount(t *testing.T) {
	if got := Count(Pairs([]int{4, 5, 6, 7, 8})); got != 4 {
		t.Errorf("Count = %d, want 4", got)
	}
}
