package batchpartial

import (
	"errors"
	"fmt"
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

var errStore = errors.New("store rejected the record")

func records(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestAllRecordsSucceed(t *testing.T) {
	got := Apply(records(50), 4, func(int) error { return nil })

	if len(got) != 50 {
		t.Fatalf("got %d outcomes, want 50", len(got))
	}
	for i, o := range got {
		if o.Record != i || o.Err != nil {
			t.Fatalf("outcome %d = %+v, want record %d with no error", i, o, i)
		}
	}
}

// TestOnlyTheFailedRecordsAreReportedFailed is the discriminator: the caller
// retries what failed, and the store is not idempotent.
func TestOnlyTheFailedRecordsAreReportedFailed(t *testing.T) {
	const n = 100

	got := Apply(records(n), 8, func(record int) error {
		if record == 2 || record == 5 {
			return fmt.Errorf("record %d: %w", record, errStore)
		}
		return nil
	})

	for i, o := range got {
		failed := i == 2 || i == 5
		if failed && o.Err == nil {
			t.Fatalf("record %d reported success, want the store error", i)
		}
		if !failed && o.Err != nil {
			t.Fatalf("record %d reported %v, want nil — it was written, and the caller "+
				"will now write it a second time", i, o.Err)
		}
	}
}

// TestFailedRecordsKeepTheirOwnErrors keeps the diagnosis usable.
func TestFailedRecordsKeepTheirOwnErrors(t *testing.T) {
	errOther := errors.New("record too large")

	got := Apply(records(10), 4, func(record int) error {
		switch record {
		case 1:
			return fmt.Errorf("record 1: %w", errStore)
		case 7:
			return fmt.Errorf("record 7: %w", errOther)
		}
		return nil
	})

	if !errors.Is(got[1].Err, errStore) {
		t.Fatalf("record 1 error = %v, want it to match errStore", got[1].Err)
	}
	if !errors.Is(got[7].Err, errOther) {
		t.Fatalf("record 7 error = %v, want it to match errOther — every record's own "+
			"failure has to survive", got[7].Err)
	}
}

// TestWholeBatchFailing keeps the all-failed case correct.
func TestWholeBatchFailing(t *testing.T) {
	got := Apply(records(20), 4, func(record int) error {
		return fmt.Errorf("record %d: %w", record, errStore)
	})

	for i, o := range got {
		if o.Err == nil {
			t.Fatalf("record %d reported success, want an error", i)
		}
	}
}

// TestLargeBatchUnderLoad applies the pressure.
func TestLargeBatchUnderLoad(t *testing.T) {
	const n, workers = 50_000, 16

	base := runtime.NumGoroutine()

	got := Apply(records(n), workers, func(record int) error {
		if record%7 == 0 {
			return fmt.Errorf("record %d: %w", record, errStore)
		}
		return nil
	})

	if len(got) != n {
		t.Fatalf("got %d outcomes, want %d", len(got), n)
	}
	failed := 0
	for i, o := range got {
		if o.Record != i {
			t.Fatalf("outcome %d belongs to record %d", i, o.Record)
		}
		if (i%7 == 0) != (o.Err != nil) {
			t.Fatalf("record %d: err = %v, want failure only for multiples of 7", i, o.Err)
		}
		if o.Err != nil {
			failed++
		}
	}
	if want := (n + 6) / 7; failed != want {
		t.Fatalf("%d records failed, want %d", failed, want)
	}

	settle(t, "the writers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
