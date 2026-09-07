package replicalag

import (
	"strconv"
	"sync"
	"testing"
)

type report struct {
	replica string
	lag     int64
}

// pad renders a replica index so lexicographic and numeric order agree.
func pad(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		return "0" + s
	}
	return s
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

func TestMonitorReportAndLag(t *testing.T) {
	cases := []struct {
		name         string
		reports      []report
		query        string
		wantLag      int64
		wantFound    bool
		wantReplicas int
		wantReports  int64
	}{
		{"first_report", []report{{"r1", 40}}, "r1", 40, true, 1, 1},
		{"latest_wins", []report{{"r1", 40}, {"r1", 5}}, "r1", 5, true, 1, 2},
		{"unknown_replica", []report{{"r1", 40}}, "r2", 0, false, 1, 1},
		{"two_replicas", []report{{"r1", 40}, {"r2", 7}}, "r2", 7, true, 2, 2},
		{"zero_lag", []report{{"r1", 0}}, "r1", 0, true, 1, 1},
		{"negative_lag", []report{{"r1", -3}}, "r1", -3, true, 1, 1},
		{"empty_name_ignored", []report{{"", 40}}, "", 0, false, 0, 0},
		{"nothing_reported", nil, "r1", 0, false, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m Monitor
			for _, r := range tc.reports {
				m.Report(r.replica, r.lag)
			}
			lag, found := m.Lag(tc.query)
			if lag != tc.wantLag || found != tc.wantFound {
				t.Errorf("Lag(%q) = %d, %v; want %d, %v", tc.query, lag, found, tc.wantLag, tc.wantFound)
			}
			if got := m.Replicas(); got != tc.wantReplicas {
				t.Errorf("Replicas() = %d, want %d", got, tc.wantReplicas)
			}
			if got := m.Reports(); got != tc.wantReports {
				t.Errorf("Reports() = %d, want %d", got, tc.wantReports)
			}
		})
	}
}

func TestMonitorLaggards(t *testing.T) {
	cases := []struct {
		name      string
		reports   []report
		threshold int64
		want      []string
	}{
		{"none_lagging", []report{{"r1", 5}, {"r2", 8}}, 50, []string{}},
		{"one_lagging", []report{{"r1", 5}, {"r2", 90}}, 50, []string{"r2"}},
		{"all_lagging", []report{{"r1", 60}, {"r2", 90}}, 50, []string{"r1", "r2"}},
		{"strictly_greater", []report{{"r1", 50}}, 50, []string{}},
		{"sorted_output", []report{{"z", 90}, {"a", 90}, {"m", 90}}, 1, []string{"a", "m", "z"}},
		{"recovery_clears", []report{{"r1", 90}, {"r1", 1}}, 50, []string{}},
		{"empty_monitor", nil, 0, []string{}},
		{"negative_threshold", []report{{"r1", 0}}, -1, []string{"r1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m Monitor
			for _, r := range tc.reports {
				m.Report(r.replica, r.lag)
			}
			if got := m.Laggards(tc.threshold); !equal(got, tc.want) {
				t.Errorf("Laggards(%d) = %v, want %v", tc.threshold, got, tc.want)
			}
		})
	}
}

// TestMonitorConcurrentReporters gives every replica its own goroutine and its
// own fixed lag value, so the final state is fully determined however the
// reports interleave.
func TestMonitorConcurrentReporters(t *testing.T) {
	const replicas, perReplica = 12, 50
	var m Monitor

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(replicas)
	for r := 0; r < replicas; r++ {
		go func(r int) {
			defer wg.Done()
			name := "replica-" + pad(r)
			lag := int64(r * 10)
			<-start
			for i := 0; i < perReplica; i++ {
				m.Report(name, lag)
			}
		}(r)
	}
	close(start)
	wg.Wait()

	if got := m.Replicas(); got != replicas {
		t.Errorf("Replicas() = %d, want %d", got, replicas)
	}
	if got := len(m.Names()); got != replicas {
		t.Errorf("len(Names()) = %d, want %d", got, replicas)
	}
	if got, want := m.Reports(), int64(replicas*perReplica); got != want {
		t.Errorf("Reports() = %d, want %d", got, want)
	}
	for r := 0; r < replicas; r++ {
		name := "replica-" + pad(r)
		lag, ok := m.Lag(name)
		if !ok {
			t.Errorf("Lag(%q) reported missing", name)
			continue
		}
		if lag != int64(r*10) {
			t.Errorf("Lag(%q) = %d, want %d", name, lag, r*10)
		}
	}
	// Replicas 6..11 have lag 60..110, so exactly six exceed 55.
	want := []string{}
	for r := 6; r < replicas; r++ {
		want = append(want, "replica-"+pad(r))
	}
	if got := m.Laggards(55); !equal(got, want) {
		t.Errorf("Laggards(55) = %v, want %v", got, want)
	}
}

// TestMonitorSameReplicaManyReporters has many goroutines report for one
// replica; the gauge must be created exactly once and never be lost.
func TestMonitorSameReplicaManyReporters(t *testing.T) {
	const workers = 64
	var m Monitor

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			m.Report("shared", 42)
		}()
	}
	close(start)
	wg.Wait()

	if got := m.Replicas(); got != 1 {
		t.Errorf("Replicas() = %d, want 1 — a duplicate gauge was created", got)
	}
	if lag, ok := m.Lag("shared"); !ok || lag != 42 {
		t.Errorf("Lag(\"shared\") = %d, %v; want 42, true", lag, ok)
	}
	if got, want := m.Reports(), int64(workers); got != want {
		t.Errorf("Reports() = %d, want %d", got, want)
	}
}

// TestMonitorReadersDuringReports runs the routing layer's reads against live
// reporting.
func TestMonitorReadersDuringReports(t *testing.T) {
	const reporters, readers = 8, 24
	var m Monitor
	m.Report("stable", 5)

	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(reporters)
	for r := 0; r < reporters; r++ {
		go func(r int) {
			defer wg.Done()
			name := "churn-" + strconv.Itoa(r)
			<-start
			for i := 0; i < 40; i++ {
				m.Report(name, int64(i))
			}
		}(r)
	}

	wg.Add(readers)
	for c := 0; c < readers; c++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 40; i++ {
				if lag, ok := m.Lag("stable"); !ok || lag != 5 {
					t.Errorf("Lag(\"stable\") = %d, %v; want 5, true", lag, ok)
					return
				}
				if n := len(m.Laggards(1000)); n != 0 {
					t.Errorf("Laggards(1000) returned %d replicas, want 0", n)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	if got := m.Replicas(); got != reporters+1 {
		t.Errorf("Replicas() = %d, want %d", got, reporters+1)
	}
}
