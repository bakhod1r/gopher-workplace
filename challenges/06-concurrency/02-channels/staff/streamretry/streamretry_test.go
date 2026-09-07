package streamretry

import (
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var errFlaky = errors.New("upstream reset")

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

// producer emits chunksPerAttempt chunks and fails for the first failures
// attempts, succeeding after that.
func producer(chunksPerAttempt, failures int, calls *atomic.Int64) func(int, chan<- Chunk) error {
	return func(attempt int, out chan<- Chunk) error {
		calls.Add(1)
		for i := 0; i < chunksPerAttempt; i++ {
			out <- Chunk{Offset: i, Bytes: 1024}
		}
		if attempt <= failures {
			return errFlaky
		}
		return nil
	}
}

// runStream drives Stream with a draining consumer and a bounded wait.
func runStream(t *testing.T, attempts, chunksPerAttempt, failures int, buf int) (int, error, int64) {
	t.Helper()
	out := make(chan Chunk, buf)
	var calls atomic.Int64

	type result struct {
		err error
	}
	res := make(chan result, 1)
	go func() { res <- result{Stream(attempts, producer(chunksPerAttempt, failures, &calls), out)} }()

	received := 0
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		for range out {
			received++
		}
	}()

	var err error
	select {
	case r := <-res:
		err = r.err
	case <-time.After(10 * time.Second):
		t.Fatal("Stream did not return")
	}
	select {
	case <-drained:
	case <-time.After(10 * time.Second):
		t.Fatal("out was never closed")
	}
	return received, err, calls.Load()
}

func TestStream(t *testing.T) {
	cases := []struct {
		name         string
		attempts     int
		chunks       int
		failures     int
		buf          int
		wantChunks   int
		wantCalls    int64
		wantExausted bool
	}{
		{"first_attempt_succeeds", 3, 4, 0, 8, 4, 1, false},
		{"one_retry", 3, 4, 1, 8, 8, 2, false},
		{"two_retries", 3, 4, 2, 8, 12, 3, false},
		{"all_attempts_fail", 3, 2, 3, 8, 6, 3, true},
		{"single_attempt_fails", 1, 2, 1, 8, 2, 1, true},
		{"attempts_clamped", 0, 2, 0, 8, 2, 1, false},
		{"unbuffered", 3, 16, 1, 0, 32, 2, false},
		{"no_chunks", 3, 0, 1, 4, 0, 2, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			got, err, calls := runStream(t, tc.attempts, tc.chunks, tc.failures, tc.buf)

			if tc.wantExausted {
				if !errors.Is(err, ErrExhausted) {
					t.Errorf("err = %v, want ErrExhausted", err)
				}
			} else if err != nil {
				t.Errorf("err = %v, want nil", err)
			}
			if got != tc.wantChunks {
				t.Errorf("consumer received %d chunks, want %d", got, tc.wantChunks)
			}
			if calls != tc.wantCalls {
				t.Errorf("produce ran %d times, want %d", calls, tc.wantCalls)
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestRetryDoesNotCloseTwice is the contract: a retried stream reuses the same
// output channel, so the close belongs at the end of the whole operation.
func TestRetryDoesNotCloseTwice(t *testing.T) {
	base := runtime.NumGoroutine()
	for _, failures := range []int{1, 2, 3, 5} {
		attempts := failures + 1
		got, err, calls := runStream(t, attempts, 3, failures, 16)
		if err != nil {
			t.Errorf("failures=%d: err = %v, want nil", failures, err)
		}
		if want := 3 * attempts; got != want {
			t.Errorf("failures=%d: received %d chunks, want %d", failures, got, want)
		}
		if calls != int64(attempts) {
			t.Errorf("failures=%d: produce ran %d times, want %d", failures, calls, attempts)
		}
	}
	waitGoroutines(t, base+2)
}

// TestScaleAndGoroutineCeiling streams 100k chunks across retries with a
// bounded goroutine count.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const chunks = 50_000
	base := runtime.NumGoroutine()
	out := make(chan Chunk, 256)
	var calls atomic.Int64

	res := make(chan error, 1)
	go func() { res <- Stream(3, producer(chunks, 1, &calls), out) }()

	received, peak, i := 0, 0, 0
	for range out {
		received++
		if i%4096 == 0 {
			if g := runtime.NumGoroutine(); g > peak {
				peak = g
			}
		}
		i++
	}

	select {
	case err := <-res:
		if err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Stream did not return")
	}

	if want := 2 * chunks; received != want {
		t.Errorf("received %d chunks, want %d", received, want)
	}
	if limit := base + 4; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestAllocationBudget grades the retry loop as allocation-free per chunk.
func TestAllocationBudget(t *testing.T) {
	const chunks = 4096
	avg := testing.AllocsPerRun(10, func() {
		out := make(chan Chunk, 128)
		var calls atomic.Int64
		go func() { _ = Stream(2, producer(chunks, 1, &calls), out) }()
		for range out {
		}
	})
	if limit := 40.0; avg > limit {
		t.Errorf("%.0f allocations per run, want <= %.0f — retrying must not allocate per chunk", avg, limit)
	}
}
