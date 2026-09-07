package suggesttake

import (
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func keep(s string) bool     { return strings.HasPrefix(s, "go-") }
func render(s string) string { return "s:" + s }

func TestTakeSuggestions(t *testing.T) {
	cases := []struct {
		name   string
		feed   []string
		sample int
		want   []string
	}{
		{"two_of_three", []string{"go-a", "x", "go-b"}, 2, []string{"s:go-a", "s:go-b"}},
		{"fewer_matches_than_sample", []string{"go-a", "x"}, 5, []string{"s:go-a"}},
		{"order_preserved", []string{"go-z", "go-a", "go-m"}, 3, []string{"s:go-z", "s:go-a", "s:go-m"}},
		{"no_matches", []string{"x", "y"}, 2, []string{}},
		{"sample_zero", []string{"go-a"}, 0, []string{}},
		{"empty_feed", nil, 3, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := TakeSuggestions(tc.feed, keep, tc.sample, render)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("TakeSuggestions() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestTakeSuggestionsStopsTheUpstream fails a take stage that walks away from
// its producers instead of shutting them down.
func TestTakeSuggestionsStopsTheUpstream(t *testing.T) {
	const n = 5000

	feed := make([]string, n)
	for i := range feed {
		feed[i] = "go-" + strconv.Itoa(i)
	}

	before := runtime.NumGoroutine()

	got := TakeSuggestions(feed, keep, 5, render)
	if len(got) != 5 {
		t.Fatalf("got %d suggestions, want 5", len(got))
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		runtime.Gosched()
		if runtime.NumGoroutine() <= before+1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pipeline goroutines still running 3s after the sample was full: %d before, %d now — the take stage never signalled stop",
				before, runtime.NumGoroutine())
		}
	}
}
