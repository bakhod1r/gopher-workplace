package compactionmerge

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// merge calls MergeSegments with a bounded wait, so a compactor that can never
// finish fails the test instead of hanging the suite.
func merge(t *testing.T, segments []string, compact func(string) string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() { done <- MergeSegments(segments, compact) }()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("MergeSegments never returned: the compactor and the caller are waiting on each other")
		return nil
	}
}

func TestMergeSegments(t *testing.T) {
	cases := []struct {
		name     string
		segments []string
		want     []string
	}{
		{"two_segments", []string{"s1", "s2"}, []string{"S1", "S2"}},
		{"single_segment", []string{"s1"}, []string{"S1"}},
		{"no_segments", nil, nil},
		{"many_segments", []string{"a", "b", "c", "d"}, []string{"A", "B", "C", "D"}},
		{"repeated_names", []string{"s1", "s1"}, []string{"S1", "S1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := merge(t, tc.segments, strings.ToUpper)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("MergeSegments = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOrderIsPreservedOverALargeLevel(t *testing.T) {
	segments := make([]string, 500)
	for i := range segments {
		segments[i] = "s" + strconv.Itoa(i)
	}

	got := merge(t, segments, strings.ToUpper)
	if len(got) != 500 {
		t.Fatalf("len = %d, want 500", len(got))
	}
	for i, name := range got {
		if want := strings.ToUpper(segments[i]); name != want {
			t.Fatalf("segment[%d] = %q, want %q", i, name, want)
		}
	}
}

func TestCompactIsCalledOncePerSegment(t *testing.T) {
	calls := make(chan string, 16)
	got := merge(t, []string{"a", "b", "c"}, func(s string) string {
		calls <- s
		return strings.ToUpper(s)
	})
	if !reflect.DeepEqual(got, []string{"A", "B", "C"}) {
		t.Fatalf("MergeSegments = %v, want [A B C]", got)
	}
	if len(calls) != 3 {
		t.Errorf("compact called %d times, want 3", len(calls))
	}
}
