package tenantscope

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errHandler = errors.New("row not found")

func TestScopeRequest(t *testing.T) {
	cases := []struct {
		name        string
		call        string // live | cancelled | expired
		metadata    map[string]string
		budget      time.Duration
		handlerFail bool
		wantReply   string
		wantErr     error
		wantHandled bool
	}{
		{"scopes_tenant_onto_context", "live", map[string]string{"tenant": "acme"}, time.Hour, false, "reply for acme", nil, true},
		{"handler_error_passes_through", "live", map[string]string{"tenant": "acme"}, time.Hour, true, "", errHandler, true},
		{"metadata_has_no_tenant", "live", map[string]string{"locale": "en"}, time.Hour, false, "", ErrNoTenant, false},
		{"tenant_is_empty", "live", map[string]string{"tenant": ""}, time.Hour, false, "", ErrNoTenant, false},
		{"nil_metadata", "live", nil, time.Hour, false, "", ErrNoTenant, false},
		{"budget_leaves_no_time", "live", map[string]string{"tenant": "acme"}, 0, false, "", context.DeadlineExceeded, false},
		{"caller_already_gone", "cancelled", map[string]string{"tenant": "acme"}, time.Hour, false, "", context.Canceled, false},
		{"inbound_deadline_expired", "expired", map[string]string{"tenant": "acme"}, time.Hour, false, "", context.DeadlineExceeded, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.WithValue(context.Background(), RequestIDKey, "req-7"))
			defer cancel()
			switch tc.call {
			case "cancelled":
				cancel()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			handled := false
			gotTenant, gotRequestID := "", ""
			hadDeadline := false
			handle := func(hctx context.Context) (string, error) {
				handled = true
				gotTenant, _ = hctx.Value(TenantKey).(string)
				gotRequestID, _ = hctx.Value(RequestIDKey).(string)
				_, hadDeadline = hctx.Deadline()
				if tc.handlerFail {
					return "", errHandler
				}
				return "reply for " + gotTenant, nil
			}

			reply, err := ScopeRequest(ctx, tc.metadata, handle, tc.budget)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ScopeRequest() error = %v, want %v", err, tc.wantErr)
			}
			if reply != tc.wantReply {
				t.Errorf("ScopeRequest() reply = %q, want %q", reply, tc.wantReply)
			}
			if handled != tc.wantHandled {
				t.Fatalf("handler called = %v, want %v", handled, tc.wantHandled)
			}
			if !handled {
				return
			}
			if gotTenant != "acme" {
				t.Errorf("handler read tenant %q, want %q", gotTenant, "acme")
			}
			if gotRequestID != "req-7" {
				t.Errorf("handler read request id %q, want %q — scoping must not drop inherited values", gotRequestID, "req-7")
			}
			if !hadDeadline {
				t.Error("handler context carried no deadline, want the per-request budget")
			}
		})
	}
}
