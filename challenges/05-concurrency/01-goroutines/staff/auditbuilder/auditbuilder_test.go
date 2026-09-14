package auditbuilder

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func events(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("evt-%07d", i)
	}
	return out
}

func check(t *testing.T, log string, size int, in []string) {
	t.Helper()
	if size != len(log) {
		t.Fatalf("reported size %d, but the log is %d bytes", size, len(log))
	}
	wantBytes := 0
	for _, e := range in {
		wantBytes += len(e) + 1
	}
	if len(log) != wantBytes {
		t.Fatalf("log is %d bytes, want %d — %d bytes were lost or duplicated", len(log), wantBytes, wantBytes-len(log))
	}
	lines := strings.Split(strings.TrimSuffix(log, "\n"), "\n")
	if len(lines) != len(in) {
		t.Fatalf("log holds %d lines, want %d", len(lines), len(in))
	}
	got := slices.Clone(lines)
	want := slices.Clone(in)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("the audit log is not the set of events: lines were interleaved or overwritten")
	}
}

func TestBuildAuditLog(t *testing.T) {
	cases := []struct {
		name    string
		events  []string
		workers int
	}{
		{"empty", nil, 4},
		{"no_workers", events(4), 0},
		{"single_event", events(1), 4},
		{"single_worker", events(500), 1},
		{"more_workers_than_events", events(3), 16},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			log, size := BuildAuditLog(tc.events, tc.workers)
			if len(tc.events) == 0 || tc.workers <= 0 {
				if log != "" || size != 0 {
					t.Fatalf("BuildAuditLog() = %q, %d, want \"\", 0", log, size)
				}
				return
			}
			check(t, log, size, tc.events)
		})
	}
}

// TestBuildAuditLogUnderLoad is the graded constraint: 100,000 audit events
// rendered by many workers must produce a log holding every line exactly once.
// A strings.Builder is a plain buffer with no lock of its own.
func TestBuildAuditLogUnderLoad(t *testing.T) {
	const n = 100_000
	in := events(n)

	for _, workers := range []int{2, 8, 32} {
		log, size := BuildAuditLog(in, workers)
		check(t, log, size, in)
	}
}
