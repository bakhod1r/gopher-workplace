package resultpublish

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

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

func TestFetch(t *testing.T) {
	cases := []struct {
		name      string
		cancelled bool
		want      string
		wantErr   error
	}{
		{"returns_result", false, "quote", nil},
		{"cancelled_request", true, "", context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancelled {
				cancel()
			}

			got, err := Fetch(ctx, func() string { return "quote" })
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Fetch() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Fetch() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFetchDeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	if _, err := Fetch(ctx, func() string { return "quote" }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Fetch() error = %v, want context.DeadlineExceeded", err)
	}
}

// TestAbandonedWorkersExit is the pressure test: 20_000 requests are cancelled
// before their work finishes, and every work goroutine publishes its result
// afterwards. Each one must be able to finish and exit even though the caller
// is long gone.
func TestAbandonedWorkersExit(t *testing.T) {
	const requests = 20_000

	base := runtime.NumGoroutine()
	release := make(chan struct{})
	entered := make(chan struct{}, requests)

	for i := 0; i < requests; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // the caller is gone before the work publishes

		_, err := Fetch(ctx, func() string {
			entered <- struct{}{}
			<-release // publish strictly after the caller has given up
			return "late"
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("request %d: Fetch() error = %v, want context.Canceled", i, err)
		}
	}

	// Every work function is now parked on the release gate.
	for i := 0; i < requests; i++ {
		select {
		case <-entered:
		case <-time.After(waitLimit):
			t.Fatalf("only %d of %d work goroutines started", i, requests)
		}
	}

	close(release)

	settle(t, "the abandoned work goroutines to exit", func() bool {
		return runtime.NumGoroutine() <= base+8
	})
}
