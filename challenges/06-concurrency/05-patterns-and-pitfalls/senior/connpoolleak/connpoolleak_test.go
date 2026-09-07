package connpoolleak

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

var errQuery = errors.New("database rejected query")

// exec fails for any query starting with "bad".
func exec(_ int, query string) (string, error) {
	if strings.HasPrefix(query, "bad") {
		return "", errQuery
	}
	return "rows:" + query, nil
}

// run executes RunQueries with a bound so a starved pool fails the test
// instead of hanging until the timeout kills the binary.
func run(t *testing.T, queries []string, size int) ([]string, int) {
	t.Helper()

	var rows []string
	var failures int
	done := make(chan struct{})
	go func() {
		defer close(done)
		rows, failures = RunQueries(queries, size, exec)
	}()

	select {
	case <-done:
		return rows, failures
	case <-time.After(5 * time.Second):
		t.Fatal("RunQueries did not return within 5s: the connection pool is empty and every remaining query is blocked on it")
		return nil, 0
	}
}

func TestRunQueries(t *testing.T) {
	cases := []struct {
		name         string
		queries      []string
		size         int
		want         []string
		wantFailures int
	}{
		{"all_good", []string{"a", "b"}, 2, []string{"rows:a", "rows:b"}, 0},
		{"order_preserved", []string{"z", "a", "m"}, 2, []string{"rows:z", "rows:a", "rows:m"}, 0},
		{"single_connection", []string{"a", "b", "c"}, 1, []string{"rows:a", "rows:b", "rows:c"}, 0},
		{"one_rejected", []string{"a", "bad-b", "c"}, 2, []string{"rows:a", "", "rows:c"}, 1},
		{"size_floored", []string{"a", "b"}, 0, []string{"rows:a", "rows:b"}, 0},
		{"no_queries", nil, 2, []string{}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, failures := run(t, tc.queries, tc.size)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RunQueries() rows = %v, want %v", got, tc.want)
			}
			if failures != tc.wantFailures {
				t.Errorf("RunQueries() failures = %d, want %d", failures, tc.wantFailures)
			}
		})
	}
}

// TestRunQueriesSurvivesRepeatedFailures runs more failing queries than the
// pool has connections. Every failure must give its connection back, or the
// pool starves and the remaining queries wait for a connection that no longer
// exists.
func TestRunQueriesSurvivesRepeatedFailures(t *testing.T) {
	const n, size = 200, 4

	queries := make([]string, n)
	wantRows := make([]string, n)
	failures := 0
	for i := range queries {
		if i%3 == 0 {
			queries[i] = "bad-" + strconv.Itoa(i)
			failures++
			continue
		}
		queries[i] = "q" + strconv.Itoa(i)
		wantRows[i] = "rows:" + queries[i]
	}

	got, gotFailures := run(t, queries, size)
	if gotFailures != failures {
		t.Errorf("failures = %d, want %d", gotFailures, failures)
	}
	if !reflect.DeepEqual(got, wantRows) {
		t.Fatalf("rows do not match the queries")
	}
}
