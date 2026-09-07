package uploadgroup

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 2 * time.Second

// settle yields until cond holds, failing the test instead of hanging.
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

var errPartRejected = errors.New("part rejected by the object store")

// uploadBounded runs UploadAll on its own goroutine so a group that never
// finishes is reported as a failure instead of hanging the suite.
func uploadBounded(t *testing.T, ctx context.Context, parts []string, put PutPart) error {
	t.Helper()
	out := make(chan error, 1)
	go func() { out <- UploadAll(ctx, parts, put) }()
	select {
	case err := <-out:
		return err
	case <-time.After(waitLimit):
		t.Fatal("UploadAll never returned: the sibling uploads were given the caller's context " +
			"instead of the group's, so the first failure never stopped them")
		return nil
	}
}

func partNames(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("part-%04d", i)
	}
	return out
}

func TestUploadAllSucceeds(t *testing.T) {
	cases := []struct {
		name  string
		parts []string
	}{
		{"single_part", partNames(1)},
		{"three_parts", partNames(3)},
		{"no_parts", nil},
		{"many_parts", partNames(64)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var uploaded int64
			err := uploadBounded(t, context.Background(), tc.parts, func(ctx context.Context, part string) error {
				atomic.AddInt64(&uploaded, 1)
				return nil
			})
			if err != nil {
				t.Fatalf("UploadAll() error = %v, want nil", err)
			}
			if got := atomic.LoadInt64(&uploaded); got != int64(len(tc.parts)) {
				t.Errorf("uploaded %d parts, want %d", got, len(tc.parts))
			}
		})
	}
}

// TestFirstFailureStopsTheSiblings is the core regression: one part is
// rejected and every other part must be told to stop.
func TestFirstFailureStopsTheSiblings(t *testing.T) {
	parts := partNames(32)

	err := uploadBounded(t, context.Background(), parts, func(ctx context.Context, part string) error {
		if part == "part-0000" {
			return errPartRejected
		}
		<-ctx.Done() // a real upload runs until it finishes or is cancelled
		return ctx.Err()
	})

	if !errors.Is(err, errPartRejected) {
		t.Fatalf("UploadAll() error = %v, want errPartRejected", err)
	}
}

// TestCallerCancellationStopsTheUpload keeps the outer path honest.
func TestCallerCancellationStopsTheUpload(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := uploadBounded(t, ctx, partNames(16), func(ctx context.Context, part string) error {
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("UploadAll() error = %v, want context.Canceled", err)
	}
}

// TestFanOutCancellationCompletes is the pressure test: a fan-out of 10_000
// parts must collapse within one bounded wait when the first part fails, and
// leave no upload goroutine behind.
func TestFanOutCancellationCompletes(t *testing.T) {
	const parts = 10_000

	base := runtime.NumGoroutine()
	var started, stopped int64

	err := uploadBounded(t, context.Background(), partNames(parts), func(ctx context.Context, part string) error {
		atomic.AddInt64(&started, 1)
		if part == "part-0000" {
			return errPartRejected
		}
		<-ctx.Done()
		atomic.AddInt64(&stopped, 1)
		return ctx.Err()
	})

	if !errors.Is(err, errPartRejected) {
		t.Fatalf("UploadAll() error = %v, want errPartRejected", err)
	}
	if got := atomic.LoadInt64(&started); got != parts {
		t.Errorf("started %d uploads, want %d", got, parts)
	}
	if got := atomic.LoadInt64(&stopped); got != parts-1 {
		t.Errorf("%d siblings stopped, want %d", got, parts-1)
	}

	settle(t, "the upload goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
