package carrierquotes

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var errCarrier = errors.New("carrier API: 429 too many requests")

var prices = map[string]int{"ups": 1200, "dhl": 1450, "fedex": 1310, "slow-post": 999}

func TestQuoteAllCarriers(t *testing.T) {
	cases := []struct {
		name        string
		checkout    string // live | cancelled | expired
		carriers    []string
		maxParallel int
		failing     string // carrier whose quote fails, "" = none
		blocking    string // carrier that blocks until cancelled, "" = none
		wantQuotes  []int
		wantErr     error
		wantCalls   int64 // -1 to skip
	}{
		{"all_carriers_quote", "live", []string{"ups", "dhl", "fedex"}, 3, "", "", []int{1200, 1450, 1310}, nil, 3},
		{"quotes_keep_carrier_order", "live", []string{"fedex", "ups", "dhl"}, 2, "", "", []int{1310, 1200, 1450}, nil, 3},
		{"no_carriers_configured", "live", nil, 2, "", "", nil, nil, 0},
		{"one_carrier_fails", "live", []string{"ups", "dhl", "fedex"}, 3, "dhl", "", nil, errCarrier, 3},
		{"failure_cancels_the_others", "live", []string{"dhl", "slow-post"}, 2, "dhl", "slow-post", nil, errCarrier, -1},
		{"checkout_already_abandoned", "cancelled", []string{"ups", "dhl"}, 2, "", "", nil, context.Canceled, 0},
		{"checkout_budget_expired", "expired", []string{"ups", "dhl"}, 2, "", "", nil, context.DeadlineExceeded, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.checkout {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			var calls, inflight, peak atomic.Int64
			cancelled := make(chan string, len(tc.carriers))

			quote := func(qctx context.Context, carrier string) (int, error) {
				calls.Add(1)
				now := inflight.Add(1)
				for {
					best := peak.Load()
					if now <= best || peak.CompareAndSwap(best, now) {
						break
					}
				}
				defer inflight.Add(-1)

				if carrier == tc.failing {
					return 0, errCarrier
				}
				if carrier == tc.blocking {
					select {
					case <-qctx.Done():
						cancelled <- carrier
						return 0, qctx.Err()
					case <-time.After(5 * time.Second):
						return 0, errors.New("carrier call was never cancelled")
					}
				}
				return prices[carrier], nil
			}

			quotes, err := QuoteAllCarriers(ctx, tc.carriers, tc.maxParallel, quote)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("QuoteAllCarriers() error = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(quotes, tc.wantQuotes) {
				t.Errorf("QuoteAllCarriers() quotes = %v, want %v", quotes, tc.wantQuotes)
			}
			if tc.wantCalls >= 0 && calls.Load() != tc.wantCalls {
				t.Errorf("quote called %d times, want %d", calls.Load(), tc.wantCalls)
			}
			if got := peak.Load(); got > int64(tc.maxParallel) {
				t.Errorf("%d carrier calls were in flight at once, want at most %d", got, tc.maxParallel)
			}
			if tc.blocking != "" {
				select {
				case <-cancelled:
				case <-time.After(5 * time.Second):
					t.Fatal("the in-flight carrier call was never cancelled by the failing sibling")
				}
			}
		})
	}
}
