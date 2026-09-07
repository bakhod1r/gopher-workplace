package retrybackoff

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

var errBroker = errors.New("broker rejected publish: not leader for partition")

func TestPublishWithBackoff(t *testing.T) {
	const base = time.Second

	cases := []struct {
		name          string
		producer      string // live | cancelled | expired
		attempts      int
		failFirst     int // number of leading attempts that are rejected
		cancelAt      int // 1-based attempt after which the context ends, 0 = never
		wantAttempts  int
		wantErr       error
		wantPublishes int
		wantSleeps    []time.Duration
	}{
		{"accepted_first_try", "live", 3, 0, 0, 1, nil, 1, nil},
		{"accepted_third_try", "live", 3, 2, 0, 3, nil, 3, []time.Duration{time.Second, 2 * time.Second}},
		{"attempts_exhausted", "live", 3, 9, 0, 3, errBroker, 3, []time.Duration{time.Second, 2 * time.Second}},
		{"single_attempt_no_backoff", "live", 1, 9, 0, 1, errBroker, 1, nil},
		{"shutdown_during_backoff", "live", 3, 9, 1, 1, context.Canceled, 1, []time.Duration{time.Second}},
		{"no_attempts_configured", "live", 0, 9, 0, 0, nil, 0, nil},
		{"producer_already_stopped", "cancelled", 3, 0, 0, 0, context.Canceled, 0, nil},
		{"outbox_budget_expired", "expired", 3, 0, 0, 0, context.DeadlineExceeded, 0, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			switch tc.producer {
			case "cancelled":
				stop()
			case "expired":
				var release context.CancelFunc
				ctx, release = context.WithTimeout(ctx, 0)
				defer release()
			}

			publishes := 0
			publish := func(pctx context.Context) error {
				publishes++
				if tc.cancelAt == publishes {
					stop()
				}
				if publishes <= tc.failFirst {
					return errBroker
				}
				return nil
			}

			var sleeps []time.Duration
			sleep := func(sctx context.Context, d time.Duration) error {
				sleeps = append(sleeps, d)
				return sctx.Err()
			}

			attempts, err := PublishWithBackoff(ctx, tc.attempts, base, publish, sleep)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PublishWithBackoff() error = %v, want %v", err, tc.wantErr)
			}
			if attempts != tc.wantAttempts {
				t.Errorf("PublishWithBackoff() attempts = %d, want %d", attempts, tc.wantAttempts)
			}
			if publishes != tc.wantPublishes {
				t.Errorf("publish called %d times, want %d", publishes, tc.wantPublishes)
			}
			if !slices.Equal(sleeps, tc.wantSleeps) {
				t.Errorf("backoff waits = %v, want %v", sleeps, tc.wantSleeps)
			}
		})
	}
}
