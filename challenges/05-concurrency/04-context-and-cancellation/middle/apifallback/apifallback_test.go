package apifallback

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	errPrimaryDown   = errors.New("primary vendor: 503 service unavailable")
	errSecondaryDown = errors.New("secondary vendor: 503 service unavailable")
)

func TestVerifyWithFallback(t *testing.T) {
	cases := []struct {
		name          string
		request       string // live | cancelled | expired
		primaryMode   string // ok | fail | honours-ctx | hangup
		secondaryMode string // ok | fail
		share         time.Duration
		wantAddress   string
		wantErr       error
		wantPrimary   int
		wantSecondary int
	}{
		{"primary_answers", "live", "ok", "ok", time.Hour, "primary: 1 Main St", nil, 1, 0},
		{"primary_fails_secondary_answers", "live", "fail", "ok", time.Hour, "secondary: 1 Main St", nil, 1, 1},
		{"primary_share_runs_out", "live", "honours-ctx", "ok", 0, "secondary: 1 Main St", nil, 1, 1},
		{"both_vendors_down", "live", "fail", "fail", time.Hour, "", errSecondaryDown, 1, 1},
		{"client_leaves_during_primary", "live", "hangup", "ok", time.Hour, "", context.Canceled, 1, 0},
		{"client_already_gone", "cancelled", "ok", "ok", time.Hour, "", context.Canceled, 0, 0},
		{"request_budget_expired", "expired", "ok", "ok", time.Hour, "", context.DeadlineExceeded, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch tc.request {
			case "cancelled":
				cancel()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			primaryCalls, secondaryCalls := 0, 0
			primaryHadDeadline := false
			primary := func(pctx context.Context) (string, error) {
				primaryCalls++
				_, primaryHadDeadline = pctx.Deadline()
				switch tc.primaryMode {
				case "fail":
					return "", errPrimaryDown
				case "honours-ctx":
					if err := pctx.Err(); err != nil {
						return "", err
					}
				case "hangup":
					cancel()
					return "", errPrimaryDown
				}
				return "primary: 1 Main St", nil
			}

			secondarySawErr := error(nil)
			secondary := func(sctx context.Context) (string, error) {
				secondaryCalls++
				secondarySawErr = sctx.Err()
				if tc.secondaryMode == "fail" {
					return "", errSecondaryDown
				}
				return "secondary: 1 Main St", nil
			}

			address, err := VerifyWithFallback(ctx, primary, secondary, tc.share)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("VerifyWithFallback() error = %v, want %v", err, tc.wantErr)
			}
			if address != tc.wantAddress {
				t.Errorf("VerifyWithFallback() address = %q, want %q", address, tc.wantAddress)
			}
			if primaryCalls != tc.wantPrimary {
				t.Errorf("primary called %d times, want %d", primaryCalls, tc.wantPrimary)
			}
			if secondaryCalls != tc.wantSecondary {
				t.Errorf("secondary called %d times, want %d", secondaryCalls, tc.wantSecondary)
			}
			if primaryCalls > 0 && !primaryHadDeadline {
				t.Error("primary context carried no deadline, want its own share of the budget")
			}
			if secondaryCalls > 0 && secondarySawErr != nil {
				t.Errorf("secondary context Err() = %v, want nil — the primary's share must not end the request", secondarySawErr)
			}
		})
	}
}
