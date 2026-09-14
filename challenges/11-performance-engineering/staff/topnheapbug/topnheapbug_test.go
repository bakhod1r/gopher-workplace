package topnheapbug

import (
	"strconv"
	"testing"
	"time"
)

func keysOf(es []Entry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Key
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

func TestTopNPicksTheLargest(t *testing.T) {
	in := []Entry{{"a", 1}, {"b", 9}, {"c", 5}, {"d", 2}}
	got := keysOf(TopN(in, 2))
	if want := []string{"b", "c"}; !equal(got, want) {
		t.Errorf("TopN = %v, want %v — the report is the hottest stacks, not the coldest", got, want)
	}
}

func TestTopNEmptyInput(t *testing.T) {
	if got := TopN(nil, 5); got != nil {
		t.Errorf("TopN = %v, want nil", got)
	}
	if got := TopN([]Entry{{"a", 1}}, 0); got != nil {
		t.Errorf("TopN = %v, want nil", got)
	}
}

func TestTopNLargerThanInput(t *testing.T) {
	in := []Entry{{"a", 3}, {"b", 7}}
	got := keysOf(TopN(in, 10))
	if want := []string{"b", "a"}; !equal(got, want) {
		t.Errorf("TopN = %v, want %v", got, want)
	}
}

func TestTopNBreaksTiesByKey(t *testing.T) {
	in := []Entry{{"z", 4}, {"a", 4}, {"m", 1}}
	got := keysOf(TopN(in, 2))
	if want := []string{"a", "z"}; !equal(got, want) {
		t.Errorf("TopN = %v, want %v", got, want)
	}
}

func TestTopNOverAStream(t *testing.T) {
	const n = 1000000
	in := make([]Entry, n)
	for i := range in {
		in[i] = Entry{Key: "k" + strconv.Itoa(i), Count: int64(i)}
	}
	done := make(chan []Entry, 1)
	go func() { done <- TopN(in, 3) }()
	select {
	case got := <-done:
		want := []string{"k999999", "k999998", "k999997"}
		if !equal(keysOf(got), want) {
			t.Errorf("TopN = %v, want %v", keysOf(got), want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("TopN over %d entries did not finish in 3s", n)
	}
}

func TestTopNHoldsOnlyNEntries(t *testing.T) {
	in := make([]Entry, 100000)
	for i := range in {
		in[i] = Entry{Key: "k" + strconv.Itoa(i), Count: int64(i % 997)}
	}
	if got := testing.AllocsPerRun(5, func() { TopN(in, 8) }); got > 16 {
		t.Errorf("AllocsPerRun = %v, want at most 16 — the selection must cost O(n) memory in the report size, not in the stream length", got)
	}
}
