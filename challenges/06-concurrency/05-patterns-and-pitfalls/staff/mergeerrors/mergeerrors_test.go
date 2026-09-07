package mergeerrors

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

var (
	errQuota   = errors.New("tenant quota exceeded")
	errTimeout = errors.New("shard timed out")
)

func TestAllShardsSucceed(t *testing.T) {
	if err := RunAll(8, func(int) error { return nil }); err != nil {
		t.Fatalf("RunAll() = %v, want nil", err)
	}
}

func TestSingleFailureIsReported(t *testing.T) {
	err := RunAll(8, func(shard int) error {
		if shard == 3 {
			return fmt.Errorf("shard 3: %w", errQuota)
		}
		return nil
	})

	if !errors.Is(err, errQuota) {
		t.Fatalf("RunAll() = %v, want it to match errQuota", err)
	}
}

// TestEveryFailureSurvives is the discriminator: two different failures happen
// at once, and the alert router matches on both.
func TestEveryFailureSurvives(t *testing.T) {
	const shards = 32

	base := runtime.NumGoroutine()

	err := RunAll(shards, func(shard int) error {
		switch shard {
		case 5:
			return fmt.Errorf("shard 5: %w", errQuota)
		case 17:
			return fmt.Errorf("shard 17: %w", errTimeout)
		}
		return nil
	})

	if err == nil {
		t.Fatal("RunAll() = nil, want the failures")
	}
	if !errors.Is(err, errQuota) {
		t.Fatalf("RunAll() = %v — the quota breach was dropped, so the quota alert never "+
			"fires", err)
	}
	if !errors.Is(err, errTimeout) {
		t.Fatalf("RunAll() = %v — the shard timeout was dropped", err)
	}

	settle(t, "the shard tasks to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestAllShardsFailing is the bad-deploy shape.
func TestAllShardsFailing(t *testing.T) {
	const shards = 64

	err := RunAll(shards, func(shard int) error {
		return fmt.Errorf("shard %d: %w", shard, errQuota)
	})

	if err == nil {
		t.Fatal("RunAll() = nil, want an error")
	}

	msg := err.Error()
	for _, shard := range []int{0, shards / 2, shards - 1} {
		if !contains(msg, fmt.Sprintf("shard %d:", shard)) {
			t.Fatalf("the error does not mention shard %d — the on-call engineer cannot "+
				"tell one failing shard from all of them:\n%s", shard, msg)
		}
	}
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

// TestErrorsUnwrapAsAList keeps the joined error inspectable.
func TestErrorsUnwrapAsAList(t *testing.T) {
	err := RunAll(4, func(shard int) error {
		if shard%2 == 0 {
			return fmt.Errorf("shard %d: %w", shard, errQuota)
		}
		return nil
	})

	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatalf("the result does not unwrap to a list of errors (%T) — callers cannot "+
			"inspect the individual failures", err)
	}
	if got := len(joined.Unwrap()); got != 2 {
		t.Fatalf("the result holds %d errors, want 2", got)
	}
}
