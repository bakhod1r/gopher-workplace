package sitemapfetcher

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

var errUnreachable = errors.New("target unreachable")

func targets(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("target-%d", i)
	}
	return out
}

// worker succeeds for every target except those containing "bad".
func worker(target string) (string, error) {
	if strings.Contains(target, "bad") {
		return "", errUnreachable
	}
	return "ok-" + target, nil
}

// waitGoroutines fails the test if the goroutine count does not fall back to
// limit within a bounded window — a leak must be reported, never waited on.
func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d: senders are blocked forever", runtime.NumGoroutine(), limit)
}

func TestFetchSitemaps(t *testing.T) {
	cases := []struct {
		name    string
		items   []string
		wantErr bool
	}{
		{"all_ok", targets(4), false},
		{"single", []string{"target-0"}, false},
		{"empty", nil, false},
		{"first_fails", append([]string{"bad-0"}, targets(32)...), true},
		{"middle_fails", append(targets(16), append([]string{"bad-1"}, targets(16)...)...), true},
		{"only_failure", []string{"bad-0"}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			got, err := FetchSitemaps(tc.items, worker)
			if tc.wantErr {
				if !errors.Is(err, errUnreachable) {
					t.Fatalf("err = %v, want errUnreachable", err)
				}
				if got != nil {
					t.Errorf("map = %v, want nil on error", got)
				}
				waitGoroutines(t, base+2)
				return
			}
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if len(got) != len(tc.items) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.items))
			}
			for _, target := range tc.items {
				if got[target] != "ok-"+target {
					t.Errorf("out[%q] = %q, want %q", target, got[target], "ok-"+target)
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}
