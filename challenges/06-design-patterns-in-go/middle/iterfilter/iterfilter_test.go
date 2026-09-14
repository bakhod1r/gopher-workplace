package iterfilter

import (
	"iter"
	"slices"
	"testing"
)

func even(v int) bool  { return v%2 == 0 }
func double(v int) int { return v * 2 }

// counted yields 1..n, recording how many values it produced.
func counted(n int, produced *int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			*produced++
			if !yield(i) {
				return
			}
		}
	}
}

func collect(seq iter.Seq[int]) []int {
	var out []int
	for v := range seq {
		out = append(out, v)
	}
	return out
}

func TestOf(t *testing.T) {
	if got, want := collect(Of(1, 2, 3)), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("Of yielded %v, want %v", got, want)
	}
	if got := collect(Of()); len(got) != 0 {
		t.Errorf("Of() yielded %v, want nothing", got)
	}
}

func TestFilterKeepsMatches(t *testing.T) {
	got := collect(Filter(Of(1, 2, 3, 4, 5, 6), even))
	if want := []int{2, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("Filter yielded %v, want %v", got, want)
	}
}

func TestFilterNoMatches(t *testing.T) {
	if got := collect(Filter(Of(1, 3, 5), even)); len(got) != 0 {
		t.Errorf("Filter yielded %v, want nothing", got)
	}
}

func TestMap(t *testing.T) {
	got := collect(Map(Of(1, 2, 3), double))
	if want := []int{2, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("Map yielded %v, want %v", got, want)
	}
}

func TestPipelineOrder(t *testing.T) {
	got := collect(Map(Filter(Of(1, 2, 3, 4), even), double))
	if want := []int{4, 8}; !slices.Equal(got, want) {
		t.Errorf("Map(Filter(...)) yielded %v, want %v", got, want)
	}
}

func TestFirst(t *testing.T) {
	if v, ok := First(Of(7, 8)); v != 7 || !ok {
		t.Errorf("First = %d, %v, want 7, true", v, ok)
	}
	if v, ok := First(Of()); v != 0 || ok {
		t.Errorf("First of an empty sequence = %d, %v, want 0, false", v, ok)
	}
}

func TestBuildingAPipelineReadsNothing(t *testing.T) {
	produced := 0
	_ = Map(Filter(counted(100, &produced), even), double)

	if produced != 0 {
		t.Errorf("building the pipeline read %d values, want 0: a seq-to-seq stage must not consume until it is ranged",
			produced)
	}
}

func TestPipelineIsLazy(t *testing.T) {
	produced := 0
	seq := Map(Filter(counted(1000, &produced), even), double)

	v, ok := First(seq)

	if v != 4 || !ok {
		t.Fatalf("First = %d, %v, want 4, true", v, ok)
	}
	if produced != 2 {
		t.Errorf("the source produced %d values to deliver the first result, want 2: the pipeline must stop as soon as its consumer does",
			produced)
	}
}

func TestFilterStopsTheSourceOnBreak(t *testing.T) {
	produced := 0
	for range Filter(counted(1000, &produced), even) {
		break
	}
	if produced != 2 {
		t.Errorf("the source produced %d values after the consumer broke on the first match, want 2", produced)
	}
}

func TestMapRunsOncePerConsumedValue(t *testing.T) {
	calls := 0
	f := func(v int) int { calls++; return v }

	for range Map(Of(1, 2, 3, 4, 5), f) {
		break
	}
	if calls != 1 {
		t.Errorf("the mapping function ran %d times for one consumed value, want 1", calls)
	}
}

func TestPipelineIsRestartable(t *testing.T) {
	seq := Filter(Of(1, 2, 3, 4), even)
	a, b := collect(seq), collect(seq)
	if want := []int{2, 4}; !slices.Equal(a, want) || !slices.Equal(b, want) {
		t.Errorf("ranged the same sequence twice: %v then %v, want %v both times", a, b, want)
	}
}
