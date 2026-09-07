package sessionwatch

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errSessionRevoked = errors.New("session revoked by the identity provider")

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

// stopReason reads the watcher's outcome. It reports ok=false when the watcher
// is still running after the bounded wait — that is a leaked goroutine.
func stopReason(t *testing.T, stopped <-chan error) (error, bool) {
	t.Helper()
	select {
	case err := <-stopped:
		return err, true
	case <-time.After(waitLimit):
		return nil, false
	}
}

func closed(t *testing.T, stopped <-chan error) bool {
	t.Helper()
	select {
	case _, open := <-stopped:
		return !open
	case <-time.After(waitLimit):
		return false
	}
}

func accepting(calls *int) Revalidate {
	return func(ctx context.Context) error {
		*calls++
		return nil
	}
}

func rejecting(calls *int) Revalidate {
	return func(ctx context.Context) error {
		*calls++
		return errSessionRevoked
	}
}

func TestWatchSession(t *testing.T) {
	cases := []struct {
		name      string
		check     func(*int) Revalidate
		preTicks  int
		logout    bool
		closeTick bool
		wantErr   error
		wantCalls int
	}{
		{"logout_stops_the_watcher", accepting, 0, true, false, context.Canceled, 0},
		{"logout_after_some_ticks", accepting, 2, true, false, context.Canceled, 2},
		{"provider_rejects", rejecting, 1, false, false, errSessionRevoked, 1},
		{"ticks_stop", accepting, 2, false, true, nil, 2},
		{"immediate_tick_close", accepting, 0, false, true, nil, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			ticks := make(chan struct{})
			calls := 0
			stopped := WatchSession(ctx, ticks, tc.check(&calls))

			for i := 0; i < tc.preTicks; i++ {
				ticks <- struct{}{}
			}
			if tc.logout {
				cancel()
			}
			if tc.closeTick {
				close(ticks)
			}

			if tc.wantErr == nil {
				if !closed(t, stopped) {
					t.Fatal("watcher goroutine still running, want it stopped")
				}
			} else {
				err, ok := stopReason(t, stopped)
				if !ok {
					t.Fatal("watcher goroutine outlived its context, want it stopped with a reason")
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("watcher stopped with %v, want %v", err, tc.wantErr)
				}
				if !closed(t, stopped) {
					t.Error("watcher channel not closed after the watcher stopped")
				}
			}
			if calls != tc.wantCalls {
				t.Errorf("revalidated %d times, want %d", calls, tc.wantCalls)
			}
		})
	}
}
