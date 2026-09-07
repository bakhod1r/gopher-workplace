package notifyworker

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	errChannelDown = errors.New("delivery channel unavailable")
	errAuditFailed = errors.New("audit write failed")
	errNotStopped  = errors.New("worker was never cancelled")
)

// waitLimit bounds every wait: running out is reported as a failure rather
// than left to hang.
const waitLimit = 2 * time.Second

func delivers() Deliver {
	return func(ctx context.Context, channel int) error { return nil }
}

func channelDown() Deliver {
	return func(ctx context.Context, channel int) error { return errChannelDown }
}

// openTransaction models the audit writer holding a transaction open until its
// context ends, and reporting the reason it saw.
func openTransaction(observed chan<- error) WriteAudit {
	return func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			observed <- ctx.Err()
			return ctx.Err()
		case <-time.After(waitLimit):
			observed <- errNotStopped
			return errNotStopped
		}
	}
}

func quickAudit() WriteAudit {
	return func(ctx context.Context) error { return ctx.Err() }
}

func failingAudit() WriteAudit {
	return func(ctx context.Context) error { return errAuditFailed }
}

func TestNotify(t *testing.T) {
	observed := make(chan error, 4)

	cases := []struct {
		name         string
		channels     []Deliver
		audit        WriteAudit
		wantErr      error
		wantObserved bool
	}{
		{"no_channels", nil, quickAudit(), ErrNoChannels, false},
		{"all_channels_deliver", []Deliver{delivers(), delivers()}, quickAudit(), nil, false},
		{"audit_fails", []Deliver{delivers()}, failingAudit(), errAuditFailed, false},
		{"channel_failure_cancels_audit", []Deliver{channelDown(), delivers()}, openTransaction(observed), errChannelDown, true},
		{"single_channel_failure", []Deliver{channelDown()}, openTransaction(observed), errChannelDown, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Notify(context.Background(), tc.channels, tc.audit)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Notify() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantObserved {
				if reason := <-observed; !errors.Is(reason, context.Canceled) {
					t.Errorf("audit writer stopped with %v, want %v", reason, context.Canceled)
				}
			}
		})
	}
}
