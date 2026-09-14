package contentionrankstablebug

import (
	"strconv"
	"testing"
)

func namesOf(sites []Site) []string {
	out := make([]string, len(sites))
	for i, s := range sites {
		out[i] = s.Name
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestRankOrdersByWaitTime(t *testing.T) {
	got := namesOf(Rank([]Site{{"b", 1}, {"a", 9}, {"c", 5}}))
	want := []string{"a", "c", "b"}
	if !equal(got, want) {
		t.Errorf("Rank = %v, want %v", got, want)
	}
}

func TestTopNAndNames(t *testing.T) {
	sites := []Site{{"a", 1}, {"b", 9}, {"c", 4}}
	if got := namesOf(TopN(sites, 1)); !equal(got, []string{"b"}) {
		t.Errorf("TopN = %v, want [b]", got)
	}
	if got := TopN(sites, 99); len(got) != 3 {
		t.Errorf("TopN(99) returned %d sites, want 3", len(got))
	}
	if got := Names(sites); !equal(got, []string{"b", "c", "a"}) {
		t.Errorf("Names = %v, want [b c a]", got)
	}
}

func TestTiesBreakByName(t *testing.T) {
	got := namesOf(Rank([]Site{{"b", 5}, {"a", 5}}))
	if !equal(got, []string{"a", "b"}) {
		t.Errorf("Rank = %v, want [a b] — sites with equal wait time have no tie-breaker", got)
	}
}

func TestRankIsIndependentOfInputOrder(t *testing.T) {
	forward := []Site{{"a", 5}, {"b", 5}, {"c", 5}, {"d", 9}}
	reverse := []Site{{"d", 9}, {"c", 5}, {"b", 5}, {"a", 5}}
	got := namesOf(Rank(forward))
	other := namesOf(Rank(reverse))
	if !equal(got, other) {
		t.Errorf("Rank(forward) = %v, Rank(reverse) = %v — the report depends on the order the profile arrived in", got, other)
	}
}

func TestRankIsStableAcrossRepeatedCalls(t *testing.T) {
	sites := []Site{{"x", 3}, {"y", 3}, {"z", 3}, {"w", 3}}
	first := namesOf(Rank(sites))
	want := []string{"w", "x", "y", "z"}
	if !equal(first, want) {
		t.Errorf("Rank = %v, want %v — equal-weight sites must come back in name order", first, want)
	}
}

func TestRankAtScaleIsDeterministic(t *testing.T) {
	const n = 20_000
	forward := make([]Site, n)
	for i := range forward {
		forward[i] = Site{Name: "site" + strconv.Itoa(100_000+i), Waits: int64(i % 8)}
	}
	reverse := make([]Site, n)
	for i := range forward {
		reverse[n-1-i] = forward[i]
	}
	a := namesOf(Rank(forward))
	b := namesOf(Rank(reverse))
	if !equal(a, b) {
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("ranked position %d = %q for one permutation and %q for another — with %d sites over 8 weight levels the ranking is not deterministic", i, a[i], b[i], n)
			}
		}
	}
}
