package pushspawn

import (
	"errors"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

var errGone = errors.New("device token no longer registered")

// push rejects any token starting with "gone".
func push(token string) error {
	if strings.HasPrefix(token, "gone") {
		return errGone
	}
	return nil
}

func TestFanOutPush(t *testing.T) {
	cases := []struct {
		name   string
		tokens []string
		limit  int
		want   int
	}{
		{"all_delivered", []string{"a", "b", "c"}, 2, 3},
		{"one_stale", []string{"a", "gone-b"}, 2, 1},
		{"all_stale", []string{"gone-a", "gone-b"}, 2, 0},
		{"limit_floored", []string{"a", "b"}, 0, 2},
		{"single_token", []string{"solo"}, 5, 1},
		{"no_devices", nil, 3, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FanOutPush(tc.tokens, tc.limit, push)
			if got != tc.want {
				t.Errorf("FanOutPush(%v, %d) = %d, want %d", tc.tokens, tc.limit, got, tc.want)
			}
		})
	}
}

// TestFanOutPushBoundsLiveGoroutines pins the memory contract. Every push
// blocks until the test releases it, so the number of goroutines the fan-out
// has created is observable: a correct limiter parks the *caller* on the
// semaphore and never has more than limit+2 goroutines alive.
func TestFanOutPushBoundsLiveGoroutines(t *testing.T) {
	const n, limit = 20000, 4

	tokens := make([]string, n)
	for i := range tokens {
		tokens[i] = "t" + strconv.Itoa(i)
	}

	release := make(chan struct{})
	entered := make(chan struct{}, n)

	before := runtime.NumGoroutine()
	done := make(chan int, 1)
	go func() {
		done <- FanOutPush(tokens, limit, func(token string) error {
			entered <- struct{}{}
			<-release
			return push(token)
		})
	}()

	// Wait until the fan-out is genuinely running.
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("no push started within 5s")
	}

	var peak int
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if live := runtime.NumGoroutine() - before; live > peak {
			peak = live
		}
		runtime.Gosched()
	}
	close(release)

	select {
	case got := <-done:
		if got != n {
			t.Fatalf("FanOutPush() = %d, want %d", got, n)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("FanOutPush did not return within 10s")
	}

	if peak > limit+3 {
		t.Errorf("peak live goroutines = %d for a limit of %d — one goroutine is spawned per token instead of per slot", peak, limit)
	}

}
