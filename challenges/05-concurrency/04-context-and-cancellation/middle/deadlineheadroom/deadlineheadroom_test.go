package deadlineheadroom

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errUnavailable = errors.New("downstream: connection refused")

func TestCallWithHeadroom(t *testing.T) {
	cases := []struct {
		name         string
		inbound      string // deadline | none | cancelled | expired
		remaining    time.Duration
		headroom     time.Duration
		downstream   string // ok | fail
		wantReply    string
		wantErr      error
		wantCalls    int
		wantDeadline bool
	}{
		{"forwards_with_headroom", "deadline", time.Hour, time.Minute, "ok", "inventory: 12", nil, 1, true},
		{"zero_headroom_forwards_full_budget", "deadline", time.Hour, 0, "ok", "inventory: 12", nil, 1, true},
		{"no_inbound_deadline", "none", 0, time.Minute, "ok", "inventory: 12", nil, 1, false},
		{"downstream_error_passes_through", "deadline", time.Hour, time.Minute, "fail", "", errUnavailable, 1, true},
		{"headroom_exceeds_remaining", "deadline", time.Hour, 2 * time.Hour, "ok", "", ErrInsufficientDeadline, 0, false},
		{"caller_already_gone", "cancelled", 0, time.Minute, "ok", "", context.Canceled, 0, false},
		{"inbound_deadline_expired", "expired", 0, time.Minute, "ok", "", context.DeadlineExceeded, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			var inboundDeadline time.Time
			switch tc.inbound {
			case "deadline":
				inboundDeadline = time.Now().Add(tc.remaining)
				var cancel context.CancelFunc
				ctx, cancel = context.WithDeadline(ctx, inboundDeadline)
				defer cancel()
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			calls := 0
			var gotDeadline time.Time
			gotHasDeadline := false
			call := func(cctx context.Context) (string, error) {
				calls++
				gotDeadline, gotHasDeadline = cctx.Deadline()
				if tc.downstream == "fail" {
					return "", errUnavailable
				}
				return "inventory: 12", nil
			}

			reply, err := CallWithHeadroom(ctx, tc.headroom, call)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("CallWithHeadroom() error = %v, want %v", err, tc.wantErr)
			}
			if reply != tc.wantReply {
				t.Errorf("CallWithHeadroom() reply = %q, want %q", reply, tc.wantReply)
			}
			if calls != tc.wantCalls {
				t.Fatalf("downstream called %d times, want %d", calls, tc.wantCalls)
			}
			if calls == 0 {
				return
			}
			if gotHasDeadline != tc.wantDeadline {
				t.Fatalf("downstream context has deadline = %v, want %v", gotHasDeadline, tc.wantDeadline)
			}
			if !tc.wantDeadline {
				return
			}
			want := inboundDeadline.Add(-tc.headroom)
			if !gotDeadline.Equal(want) {
				t.Errorf("downstream deadline = %v, want inbound deadline minus headroom (%v)", gotDeadline, want)
			}
		})
	}
}
