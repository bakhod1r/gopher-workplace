package strategysort

import (
	"slices"
	"testing"
)

func input() []Person {
	return []Person{{"Bo", 30}, {"Al", 25}, {"Cy", 30}, {"Di", 25}}
}

func names(people []Person) []string {
	out := make([]string, len(people))
	for i, p := range people {
		out[i] = p.Name
	}
	return out
}

func TestSortByName(t *testing.T) {
	got := names(Sort(input(), ByName))
	if want := []string{"Al", "Bo", "Cy", "Di"}; !slices.Equal(got, want) {
		t.Errorf("ByName = %v, want %v", got, want)
	}
}

func TestSortByAgeIsStable(t *testing.T) {
	got := names(Sort(input(), ByAge))
	if want := []string{"Al", "Di", "Bo", "Cy"}; !slices.Equal(got, want) {
		t.Errorf("ByAge = %v, want %v (equal ages keep input order)", got, want)
	}
}

func TestSortByAgeDescIsStable(t *testing.T) {
	got := names(Sort(input(), ByAgeDesc))
	if want := []string{"Bo", "Cy", "Al", "Di"}; !slices.Equal(got, want) {
		t.Errorf("ByAgeDesc = %v, want %v (equal ages keep input order)", got, want)
	}
}

func TestNilStrategyIsByName(t *testing.T) {
	got := names(Sort(input(), nil))
	if want := []string{"Al", "Bo", "Cy", "Di"}; !slices.Equal(got, want) {
		t.Errorf("Sort(_, nil) = %v, want %v", got, want)
	}
}

func TestInputIsNotModified(t *testing.T) {
	in := input()
	_ = Sort(in, ByAge)
	if got := names(in); !slices.Equal(got, []string{"Bo", "Al", "Cy", "Di"}) {
		t.Errorf("input = %v, want it untouched", got)
	}
}

func TestResultDoesNotAliasInput(t *testing.T) {
	in := input()
	out := Sort(in, ByName)
	out[0].Name = "MUTATED"
	if in[1].Name != "Al" {
		t.Error("writing to the result changed the input; Sort must return a copy")
	}
}

func TestCustomStrategy(t *testing.T) {
	byNameDesc := func(a, b Person) bool { return a.Name > b.Name }
	got := names(Sort(input(), byNameDesc))
	if want := []string{"Di", "Cy", "Bo", "Al"}; !slices.Equal(got, want) {
		t.Errorf("custom strategy = %v, want %v", got, want)
	}
}

func TestEmptyAndSingle(t *testing.T) {
	if got := Sort(nil, ByName); len(got) != 0 {
		t.Errorf("Sort(nil, ByName) = %v, want empty", got)
	}
	if got := Sort([]Person{{"Al", 1}}, ByAge); len(got) != 1 || got[0].Name != "Al" {
		t.Errorf("Sort(single) = %v, want [{Al 1}]", got)
	}
}
