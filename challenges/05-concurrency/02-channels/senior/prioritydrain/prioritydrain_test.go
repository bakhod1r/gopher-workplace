package prioritydrain

import (
	"sort"
	"strconv"
	"testing"
	"time"
)

func lane(orders ...string) <-chan string {
	ch := make(chan string, len(orders))
	for _, o := range orders {
		ch <- o
	}
	close(ch)
	return ch
}

// drain calls DrainLanes with a bounded wait, so a drain that never terminates
// fails the test instead of hanging the suite.
func drain(t *testing.T, express, standard <-chan string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() { done <- DrainLanes(express, standard) }()

	select {
	case got := <-done:
		sort.Strings(got)
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("DrainLanes never returned: one lane is starving the other")
		return nil
	}
}

func equal(got, want []string) bool {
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

func TestDrainLanes(t *testing.T) {
	cases := []struct {
		name              string
		express, standard []string
		want              []string
	}{
		{"both_lanes", []string{"e1"}, []string{"s1"}, []string{"e1", "s1"}},
		{"express_empty", nil, []string{"s1", "s2"}, []string{"s1", "s2"}},
		{"standard_empty", []string{"e1", "e2"}, nil, []string{"e1", "e2"}},
		{"both_empty", nil, nil, nil},
		{"uneven_lanes", []string{"e1"}, []string{"s1", "s2", "s3"}, []string{"e1", "s1", "s2", "s3"}},
		{"express_heavy", []string{"e1", "e2", "e3"}, []string{"s1"}, []string{"e1", "e2", "e3", "s1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(t, lane(tc.express...), lane(tc.standard...))
			want := append([]string(nil), tc.want...)
			sort.Strings(want)
			if !equal(got, want) {
				t.Errorf("DrainLanes = %v, want %v", got, want)
			}
		})
	}
}

func TestExpressClosingFirstDoesNotStarveStandard(t *testing.T) {
	express := lane() // closed and empty from the start
	standard := make(chan string, 3)
	standard <- "s1"
	standard <- "s2"
	close(standard)

	got := drain(t, express, standard)
	if !equal(got, []string{"s1", "s2"}) {
		t.Errorf("DrainLanes = %v, want [s1 s2]", got)
	}
}

func TestNothingIsDroppedUnderLoad(t *testing.T) {
	var e, s []string
	for i := 0; i < 200; i++ {
		e = append(e, "e"+strconv.Itoa(i))
		s = append(s, "s"+strconv.Itoa(i))
	}
	if got := drain(t, lane(e...), lane(s...)); len(got) != 400 {
		t.Errorf("drained %d orders, want 400", len(got))
	}
}
