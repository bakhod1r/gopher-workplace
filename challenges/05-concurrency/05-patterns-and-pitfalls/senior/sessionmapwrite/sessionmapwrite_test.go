package sessionmapwrite

import (
	"reflect"
	"strconv"
	"testing"
)

func resolve(token string) string { return "acct:" + token }

func TestBuildIndex(t *testing.T) {
	cases := []struct {
		name    string
		tokens  []string
		workers int
		want    map[string]string
	}{
		{"two_tokens", []string{"t1", "t2"}, 2,
			map[string]string{"t1": "acct:t1", "t2": "acct:t2"}},
		{"single_worker", []string{"t1", "t2", "t3"}, 1,
			map[string]string{"t1": "acct:t1", "t2": "acct:t2", "t3": "acct:t3"}},
		{"worker_count_floored", []string{"solo"}, 0,
			map[string]string{"solo": "acct:solo"}},
		{"duplicate_token", []string{"t1", "t1"}, 2,
			map[string]string{"t1": "acct:t1"}},
		{"no_tokens", nil, 2, map[string]string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildIndex(tc.tokens, tc.workers, resolve)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BuildIndex() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestBuildIndexUnderLoad is the case that matters: eight workers writing the
// same map. Unsynchronised map writes are a data race, and the Go runtime
// aborts the process rather than corrupting the map quietly.
func TestBuildIndexUnderLoad(t *testing.T) {
	const n = 4000

	tokens := make([]string, n)
	want := make(map[string]string, n)
	for i := range tokens {
		tokens[i] = "t" + strconv.Itoa(i)
		want[tokens[i]] = resolve(tokens[i])
	}

	got := BuildIndex(tokens, 8, resolve)
	if len(got) != n {
		t.Fatalf("index holds %d entries, want %d", len(got), n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("index contents do not match the tokens")
	}
}
