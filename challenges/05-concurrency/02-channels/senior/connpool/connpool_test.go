package connpool

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRunQueries(t *testing.T) {
	cases := []struct {
		name    string
		queries []string
		limit   int
		want    []string
	}{
		{"three_queries_limit_two", []string{"q1", "q2", "q3"}, 2, []string{"Q1", "Q2", "Q3"}},
		{"single_query", []string{"q1"}, 4, []string{"Q1"}},
		{"no_queries", nil, 2, nil},
		{"limit_one", []string{"a", "b", "c"}, 1, []string{"A", "B", "C"}},
		{"limit_zero_means_one", []string{"a", "b"}, 0, []string{"A", "B"}},
		{"limit_above_query_count", []string{"a", "b"}, 99, []string{"A", "B"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RunQueries(tc.queries, tc.limit, strings.ToUpper)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RunQueries = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestConnectionsNeverExceedTheLimit blocks every query and counts how many
// reach the database at once. A pool with the right size cannot admit more
// than `limit` of them, so the (limit+1)-th arrival never happens.
func TestConnectionsNeverExceedTheLimit(t *testing.T) {
	const (
		limit   = 2
		queries = 8
	)

	names := make([]string, queries)
	for i := range names {
		names[i] = "q" + strconv.Itoa(i)
	}

	arrived := make(chan struct{}, queries)
	release := make(chan struct{})
	done := make(chan []string, 1)

	go func() {
		done <- RunQueries(names, limit, func(q string) string {
			arrived <- struct{}{}
			<-release
			return strings.ToUpper(q)
		})
	}()

	for i := 0; i < limit; i++ {
		select {
		case <-arrived:
		case <-time.After(3 * time.Second):
			t.Fatal("the pool did not open the connections it is allowed to")
		}
	}

	select {
	case <-arrived:
		close(release)
		<-done
		t.Fatalf("a %d-th query reached the database: the pool is not limiting connections", limit+1)
	case <-time.After(300 * time.Millisecond):
		// Correct: the pool is holding the rest back.
	}

	close(release)

	select {
	case got := <-done:
		if len(got) != queries {
			t.Errorf("RunQueries returned %d rows, want %d", len(got), queries)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("RunQueries never returned")
	}
}

func TestEveryQueryRunsOnce(t *testing.T) {
	names := make([]string, 200)
	for i := range names {
		names[i] = "q" + strconv.Itoa(i)
	}
	got := RunQueries(names, 8, strings.ToUpper)
	for i, row := range got {
		if want := strings.ToUpper(names[i]); row != want {
			t.Fatalf("row[%d] = %q, want %q", i, row, want)
		}
	}
}
