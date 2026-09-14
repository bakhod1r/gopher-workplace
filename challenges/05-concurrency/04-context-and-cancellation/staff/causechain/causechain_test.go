package causechain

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

var (
	errQuota   = errors.New("tenant quota exceeded")
	errUpstrem = errors.New("upstream refused the batch")
)

func TestCause(t *testing.T) {
	cases := []struct {
		name    string
		acts    []func(*Job)
		want    error
		wantErr error
	}{
		{"live_job", nil, nil, nil},
		{"failed_once", []func(*Job){func(j *Job) { j.Fail(errQuota) }}, errQuota, context.Canceled},
		{"shutdown_only", []func(*Job){func(j *Job) { j.Shutdown() }}, ErrShutdown, context.Canceled},
		{"fail_then_shutdown", []func(*Job){
			func(j *Job) { j.Fail(errQuota) },
			func(j *Job) { j.Shutdown() },
		}, errQuota, context.Canceled},
		{"shutdown_then_fail", []func(*Job){
			func(j *Job) { j.Shutdown() },
			func(j *Job) { j.Fail(errQuota) },
		}, ErrShutdown, context.Canceled},
		{"two_failures", []func(*Job){
			func(j *Job) { j.Fail(errQuota) },
			func(j *Job) { j.Fail(errUpstrem) },
		}, errQuota, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			j := NewJob(context.Background())
			for _, act := range tc.acts {
				act(j)
			}
			if got := j.Cause(); !errors.Is(got, tc.want) {
				t.Fatalf("Cause() = %v, want %v", got, tc.want)
			}
			if got := j.Err(); !errors.Is(got, tc.wantErr) {
				t.Errorf("Err() = %v, want %v", got, tc.wantErr)
			}
		})
	}
}

// TestSweptUpJobsKeepTheirFirstCause is the pressure test: a shutdown sweeps
// 100_000 jobs, some of which had already failed for their own reasons. Every
// one of those must still report the reason that actually stopped it, and the
// sweep must leave the goroutine count where it started.
func TestSweptUpJobsKeepTheirFirstCause(t *testing.T) {
	const jobs = 100_000

	base := runtime.NumGoroutine()
	parent, cancelParent := context.WithCancel(context.Background())
	defer cancelParent()

	all := make([]*Job, jobs)
	for i := range all {
		all[i] = NewJob(parent)
	}

	// Every third job fails on its own before the shutdown sweeps it up.
	for i := 0; i < jobs; i += 3 {
		all[i].Fail(errQuota)
	}
	for _, j := range all {
		j.Shutdown()
	}

	for i, j := range all {
		want := ErrShutdown
		if i%3 == 0 {
			want = errQuota
		}
		if got := j.Cause(); !errors.Is(got, want) {
			t.Fatalf("job %d: Cause() = %v, want %v — the shutdown overwrote the reason the "+
				"job actually stopped", i, got, want)
		}
	}

	settle(t, "the cancellation bookkeeping to drain",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
