package fanoutleak

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

var errScan = errors.New("scanner exited non-zero")

// scanner reports one finding per repository and fails on repositories whose
// name contains "bad".
func scanner(repo string) (int, error) {
	if strings.Contains(repo, "bad") {
		return 0, errScan
	}
	return 1, nil
}

func repos(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("repo-%d", i)
	}
	return out
}

// settled waits, bounded, for the goroutine count to come back down to the
// baseline. It never sleeps to synchronise: it yields and re-reads.
func settled(baseline int) int {
	deadline := time.Now().Add(3 * time.Second)
	last := runtime.NumGoroutine()
	for time.Now().Before(deadline) {
		last = runtime.NumGoroutine()
		if last <= baseline {
			return last
		}
		runtime.Gosched()
	}
	return last
}

func TestScanRepos(t *testing.T) {
	cases := []struct {
		name      string
		repos     []string
		wantTotal int
		wantErr   error
	}{
		{"empty", nil, 0, nil},
		{"single", repos(1), 1, nil},
		{"many", repos(64), 64, nil},
		{"one_failure", append(repos(8), "bad-repo"), 0, errScan},
		{"failure_first", append([]string{"bad-repo"}, repos(8)...), 0, errScan},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total, err := ScanRepos(tc.repos, scanner)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ScanRepos() error = %v, want %v", err, tc.wantErr)
			}
			if total != tc.wantTotal {
				t.Errorf("ScanRepos() = %d, want %d", total, tc.wantTotal)
			}
		})
	}
}

// TestScanReposLeavesNoGoroutines is the graded constraint: an abandoned fan-out
// must not cost a goroutine per repository. The early return on the first error
// stops anyone from receiving the remaining results, so the senders must not
// need a receiver to finish.
func TestScanReposLeavesNoGoroutines(t *testing.T) {
	const n = 2000

	baseline := settled(runtime.NumGoroutine())

	in := append([]string{"bad-repo"}, repos(n)...)
	if _, err := ScanRepos(in, scanner); !errors.Is(err, errScan) {
		t.Fatalf("ScanRepos() error = %v, want %v", err, errScan)
	}

	if got := settled(baseline); got > baseline {
		t.Fatalf("%d goroutines still alive after the fan-out was abandoned (baseline %d): %d senders are blocked forever", got, baseline, got-baseline)
	}
}
