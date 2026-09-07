package streamcancel

import (
	"runtime"
	"strconv"
	"testing"
	"time"
)

func notEmpty(row string) bool { return row != "bad" }

// waitForGoroutines spins (yielding, never sleeping for synchronisation) until
// the goroutine count drops back to the baseline, and fails if it never does.
func waitForGoroutines(t *testing.T, baseline int) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= baseline {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("goroutines still running: %d, baseline %d — the scanner was never cancelled",
		runtime.NumGoroutine(), baseline)
}

func TestFirstRejected(t *testing.T) {
	cases := []struct {
		name    string
		rows    []string
		wantRow string
		wantOK  bool
	}{
		{"first_of_two_bad", []string{"ok1", "bad", "bad"}, "bad", true},
		{"all_valid", []string{"ok1", "ok2"}, "", false},
		{"no_rows", nil, "", false},
		{"first_row_rejected", []string{"bad", "ok1"}, "bad", true},
		{"only_row_rejected", []string{"bad"}, "bad", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row, ok := FirstRejected(tc.rows, notEmpty)
			if row != tc.wantRow || ok != tc.wantOK {
				t.Errorf("FirstRejected = (%q, %v), want (%q, %v)", row, ok, tc.wantRow, tc.wantOK)
			}
		})
	}
}

func TestScannerIsCancelledAfterTheAnswer(t *testing.T) {
	// Settle first so the baseline is not polluted by earlier subtests.
	waitForGoroutines(t, runtime.NumGoroutine())
	baseline := runtime.NumGoroutine()

	rows := []string{"ok", "bad", "bad", "bad", "bad"}
	if row, ok := FirstRejected(rows, notEmpty); row != "bad" || !ok {
		t.Fatalf("FirstRejected = (%q, %v), want (bad, true)", row, ok)
	}

	waitForGoroutines(t, baseline)
}

func TestRepeatedScansDoNotAccumulateGoroutines(t *testing.T) {
	waitForGoroutines(t, runtime.NumGoroutine())
	baseline := runtime.NumGoroutine()

	rows := make([]string, 20)
	for i := range rows {
		rows[i] = "bad"
	}
	for i := 0; i < 25; i++ {
		if row, _ := FirstRejected(rows, notEmpty); row != "bad" {
			t.Fatalf("scan %s returned %q, want bad", strconv.Itoa(i), row)
		}
	}

	waitForGoroutines(t, baseline)
}
