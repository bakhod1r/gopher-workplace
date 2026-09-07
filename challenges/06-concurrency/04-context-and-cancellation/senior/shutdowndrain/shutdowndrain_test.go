package shutdowndrain

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errDiskFull = errors.New("disk full")

type nodeKey struct{}

// observation is what the flush saw about the context it was handed.
type observation struct {
	calls       int
	err         error
	hasDeadline bool
	node        string
}

func recording(obs *observation, ret error) Flush {
	return func(ctx context.Context) error {
		obs.calls++
		obs.err = ctx.Err()
		_, obs.hasDeadline = ctx.Deadline()
		if v, ok := ctx.Value(nodeKey{}).(string); ok {
			obs.node = v
		}
		if ret != nil {
			return ret
		}
		return ctx.Err()
	}
}

func serverCtx(cancelled bool) (context.Context, context.CancelFunc) {
	ctx := context.WithValue(context.Background(), nodeKey{}, "node-7")
	ctx, cancel := context.WithCancel(ctx)
	if cancelled {
		cancel()
	}
	return ctx, cancel
}

func TestDrainOnShutdown(t *testing.T) {
	cases := []struct {
		name        string
		cancelled   bool
		grace       time.Duration
		flushErr    error
		wantErr     error
		wantSeenErr error
	}{
		{"running_server", false, time.Hour, nil, nil, nil},
		{"after_sigterm", true, time.Hour, nil, nil, nil},
		{"after_sigterm_flush_fails", true, time.Hour, errDiskFull, errDiskFull, nil},
		{"grace_exhausted", true, 0, nil, context.DeadlineExceeded, context.DeadlineExceeded},
		{"running_server_flush_fails", false, time.Hour, errDiskFull, errDiskFull, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := serverCtx(tc.cancelled)
			defer cancel()

			var obs observation
			err := DrainOnShutdown(ctx, tc.grace, recording(&obs, tc.flushErr))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DrainOnShutdown() = %v, want %v", err, tc.wantErr)
			}
			if obs.calls != 1 {
				t.Fatalf("flush called %d times, want 1", obs.calls)
			}
			if !errors.Is(obs.err, tc.wantSeenErr) {
				t.Errorf("flush saw ctx.Err() = %v, want %v", obs.err, tc.wantSeenErr)
			}
			if !obs.hasDeadline {
				t.Error("flush context carried no deadline, want the grace budget applied")
			}
			if obs.node != "node-7" {
				t.Errorf("flush context lost its values: node = %q, want %q", obs.node, "node-7")
			}
		})
	}
}
