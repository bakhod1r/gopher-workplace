package inflightwait

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestDrainInflight(t *testing.T) {
	cases := []struct {
		name        string
		shutdown    string // live | cancelled | expired
		inflight    int
		release     bool // whether the handlers finish during the wait
		wantDrained bool
		wantErr     error
	}{
		{"nothing_in_flight", "live", 0, true, true, nil},
		{"handlers_finish_in_time", "live", 2, true, true, nil},
		{"many_handlers_finish_in_time", "live", 5, true, true, nil},
		{"grace_period_expires", "expired", 1, false, false, context.DeadlineExceeded},
		{"shutdown_cancelled_while_draining", "cancelled", 3, false, false, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.shutdown {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			var inflight sync.WaitGroup
			release := make(chan struct{})
			for i := 0; i < tc.inflight; i++ {
				inflight.Add(1)
				go func() {
					defer inflight.Done()
					<-release
				}()
			}
			if tc.release {
				close(release)
			}

			closes := 0
			closeListeners := func() { closes++ }

			drained, err := DrainInflight(ctx, &inflight, closeListeners)

			if !tc.release {
				close(release)
			}
			inflight.Wait()

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DrainInflight() error = %v, want %v", err, tc.wantErr)
			}
			if drained != tc.wantDrained {
				t.Errorf("DrainInflight() drained = %v, want %v", drained, tc.wantDrained)
			}
			if closes != 1 {
				t.Errorf("listeners closed %d times, want exactly 1 — a server that is going down must stop accepting either way", closes)
			}
		})
	}
}
