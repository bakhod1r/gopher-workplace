package authrefresh

import (
	"context"
	"errors"
	"testing"
	"time"
)

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func finished(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	case <-time.After(waitLimit):
		return false
	}
}

func live(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	default:
		return true
	}
}

func TestRefresherStop(t *testing.T) {
	cases := []struct {
		name        string
		tenants     []string
		stop        string
		wantStopped bool
		wantRunning int
	}{
		{"stop_the_only_tenant", []string{"acme"}, "acme", true, 0},
		{"stop_one_of_three", []string{"acme", "globex", "initech"}, "globex", true, 2},
		{"stop_unknown_tenant", []string{"acme"}, "hooli", false, 1},
		{"stop_with_nothing_running", nil, "acme", false, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parent, cancelParent := context.WithCancel(context.Background())
			defer cancelParent()

			r := NewRefresher()
			ctxs := make(map[string]context.Context, len(tc.tenants))
			for _, tenant := range tc.tenants {
				ctxs[tenant] = r.Start(parent, tenant)
			}

			if got := r.Stop(tc.stop); got != tc.wantStopped {
				t.Fatalf("Stop(%q) = %v, want %v", tc.stop, got, tc.wantStopped)
			}
			if got := r.Running(); got != tc.wantRunning {
				t.Errorf("Running() = %d, want %d", got, tc.wantRunning)
			}
			if stopped, ok := ctxs[tc.stop]; ok {
				if !finished(stopped) {
					t.Fatalf("context for %q still live after Stop — its refresh loop and credentials leaked", tc.stop)
				}
				if err := stopped.Err(); !errors.Is(err, context.Canceled) {
					t.Errorf("stopped context Err() = %v, want %v", err, context.Canceled)
				}
			}
			for tenant, ctx := range ctxs {
				if tenant == tc.stop {
					continue
				}
				if !live(ctx) {
					t.Errorf("context for %q was ended by stopping %q", tenant, tc.stop)
				}
			}
		})
	}
}

func TestRefresherRestartAndDoubleStop(t *testing.T) {
	t.Run("restart_replaces_the_old_context", func(t *testing.T) {
		r := NewRefresher()
		first := r.Start(context.Background(), "acme")
		second := r.Start(context.Background(), "acme")

		if !finished(first) {
			t.Fatal("first context still live after the tenant was restarted")
		}
		if !live(second) {
			t.Error("second context is already finished, want it running")
		}
		if got := r.Running(); got != 1 {
			t.Errorf("Running() = %d, want 1", got)
		}
	})

	t.Run("double_stop_is_safe", func(t *testing.T) {
		r := NewRefresher()
		ctx := r.Start(context.Background(), "acme")

		if !r.Stop("acme") {
			t.Fatal("first Stop() = false, want true")
		}
		if r.Stop("acme") {
			t.Error("second Stop() = true, want false")
		}
		if !finished(ctx) {
			t.Fatal("context still live after Stop")
		}
	})
}
