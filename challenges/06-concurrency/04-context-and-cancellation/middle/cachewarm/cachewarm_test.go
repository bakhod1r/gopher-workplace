package cachewarm

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	errRender = errors.New("template execution failed")
	errRedis  = errors.New("cache node unreachable")
)

func TestServeAndWarm(t *testing.T) {
	cases := []struct {
		name        string
		request     string // live | cancelled | expired
		render      string // ok | fail | hangup
		warmFails   bool
		budget      time.Duration
		wantBody    string
		wantErr     error
		wantWarmed  bool
		wantWarmErr error
	}{
		{"serves_then_warms", "live", "ok", false, time.Hour, "page", nil, true, nil},
		{"render_failed_so_no_warm", "live", "fail", false, time.Hour, "", errRender, false, nil},
		{"client_hung_up_after_render", "live", "hangup", false, time.Hour, "page", nil, true, nil},
		{"warm_failure_is_swallowed", "live", "ok", true, time.Hour, "page", nil, true, nil},
		{"warm_budget_is_enforced", "live", "ok", false, 0, "page", nil, true, context.DeadlineExceeded},
		{"client_already_gone", "cancelled", "ok", false, time.Hour, "", context.Canceled, false, nil},
		{"request_budget_expired", "expired", "ok", false, time.Hour, "", context.DeadlineExceeded, false, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.WithValue(context.Background(), TenantKey, "acme"))
			defer cancel()
			switch tc.request {
			case "cancelled":
				cancel()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			serve := func(sctx context.Context) (string, error) {
				switch tc.render {
				case "fail":
					return "", errRender
				case "hangup":
					cancel()
				}
				return "page", nil
			}

			warmed := false
			var warmErr error
			warmHadDeadline := false
			warmTenant := ""
			warm := func(wctx context.Context) error {
				warmed = true
				warmErr = wctx.Err()
				_, warmHadDeadline = wctx.Deadline()
				warmTenant, _ = wctx.Value(TenantKey).(string)
				if tc.warmFails {
					return errRedis
				}
				return nil
			}

			body, err := ServeAndWarm(ctx, serve, warm, tc.budget)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ServeAndWarm() error = %v, want %v", err, tc.wantErr)
			}
			if body != tc.wantBody {
				t.Errorf("ServeAndWarm() body = %q, want %q", body, tc.wantBody)
			}
			if warmed != tc.wantWarmed {
				t.Fatalf("warm called = %v, want %v", warmed, tc.wantWarmed)
			}
			if !warmed {
				return
			}
			if !errors.Is(warmErr, tc.wantWarmErr) {
				t.Errorf("warm context Err() = %v, want %v", warmErr, tc.wantWarmErr)
			}
			if !warmHadDeadline {
				t.Error("warm context carried no deadline, want one derived from budget")
			}
			if warmTenant != "acme" {
				t.Errorf("warm context tenant = %q, want %q — detaching must keep the request's values", warmTenant, "acme")
			}
		})
	}
}
