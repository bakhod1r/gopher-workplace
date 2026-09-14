package contentionrankstablebug

import (
	"strconv"
	"testing"
	"time"
)

func names(sites []Site) []string {
	out := make([]string, len(sites))
	for i, s := range sites {
		out[i] = s.Name
	}
	return out
}

func sameNames(a []Site, want []string) bool {
	got := names(a)
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestRankPutsTheWorstSiteFirst(t *testing.T) {
	got := Rank([]Site{{Name: "b", Nanos: 5}, {Name: "a", Nanos: 5}, {Name: "c", Nanos: 9}})
	want := []string{"c", "a", "b"}
	if !sameNames(got, want) {
		t.Errorf("Rank = %v, want %v", names(got), want)
	}
}

func TestRankBreaksTiesByName(t *testing.T) {
	got := Rank([]Site{{Name: "z", Nanos: 3}, {Name: "m", Nanos: 3}, {Name: "a", Nanos: 3}})
	want := []string{"a", "m", "z"}
	if !sameNames(got, want) {
		t.Errorf("Rank = %v, want %v — sites blocked for equal durations are ordered by name", names(got), want)
	}
}

func TestRankOfOneSite(t *testing.T) {
	got := Rank([]Site{{Name: "a", Nanos: 1}})
	if !sameNames(got, []string{"a"}) {
		t.Errorf("Rank = %v, want [a]", names(got))
	}
}

func TestRankEmpty(t *testing.T) {
	if got := Rank(nil); len(got) != 0 {
		t.Errorf("Rank = %v, want empty", names(got))
	}
}

func fixture(n int) []Site {
	sites := make([]Site, n)
	for i := range sites {
		sites[i] = Site{
			Name:   "site" + strconv.Itoa(i*7919%n),
			Nanos:  int64(i % 8),
			Blocks: int64(i),
		}
	}
	return sites
}

func TestRankIsTheSameReportEveryTime(t *testing.T) {
	first := names(Rank(fixture(4096)))
	for run := 0; run < 4; run++ {
		again := names(Rank(fixture(4096)))
		for i := range first {
			if first[i] != again[i] {
				t.Fatalf("run %d differs at position %d: %q vs %q — the ordering must be total, or the report moves between runs", run, i, first[i], again[i])
			}
		}
	}
}

func TestRankScalesAndStaysTotallyOrdered(t *testing.T) {
	sites := fixture(200000)
	done := make(chan []Site, 1)
	go func() { done <- Rank(sites) }()
	select {
	case got := <-done:
		if !Ordered(got) {
			t.Fatalf("ranked report is not in the required order — ties must be broken by name")
		}
		Rank(got)
		if !Ordered(got) {
			t.Fatalf("re-ranking an already ranked report changed its order")
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Rank did not order %d sites in 3s", len(sites))
	}
}
