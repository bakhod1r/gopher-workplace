package sessionrevoke

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errSyntax = errors.New("syntax error at or near SELCT")

func TestRunGuardedQuery(t *testing.T) {
	cases := []struct {
		name       string
		request    string // live | cancelled | expired
		statement  string // ok | fail | hangup-ok | hangup-fail
		wantRows   string
		wantErr    error
		wantCalls  int
		wantKilled bool
	}{
		{"rows_returned", "live", "ok", "42 rows", nil, 1, false},
		{"statement_failed", "live", "fail", "", errSyntax, 1, false},
		{"client_hung_up_mid_scan", "live", "hangup-ok", "", context.Canceled, 1, true},
		{"client_hung_up_and_driver_errored", "live", "hangup-fail", "", context.Canceled, 1, true},
		{"client_already_gone", "cancelled", "ok", "", context.Canceled, 0, false},
		{"request_budget_expired", "expired", "ok", "", context.DeadlineExceeded, 0, false},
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

			killed := make(chan struct{})
			kill := func() { close(killed) }

			calls := 0
			query := func(qctx context.Context) (string, error) {
				calls++
				switch tc.statement {
				case "fail":
					return "", errSyntax
				case "hangup-ok":
					cancel()
					return "42 rows", nil
				case "hangup-fail":
					cancel()
					return "", errSyntax
				}
				return "42 rows", nil
			}

			rows, err := RunGuardedQuery(ctx, query, kill)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunGuardedQuery() error = %v, want %v", err, tc.wantErr)
			}
			if rows != tc.wantRows {
				t.Errorf("RunGuardedQuery() rows = %q, want %q", rows, tc.wantRows)
			}
			if calls != tc.wantCalls {
				t.Errorf("query called %d times, want %d", calls, tc.wantCalls)
			}

			if tc.wantKilled {
				select {
				case <-killed:
				case <-time.After(5 * time.Second):
					t.Fatal("session was never killed after the client hung up")
				}
				return
			}
			select {
			case <-killed:
				t.Error("session was killed even though the request completed")
			default:
			}
		})
	}
}
