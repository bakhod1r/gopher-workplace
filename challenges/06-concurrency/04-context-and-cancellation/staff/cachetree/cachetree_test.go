package cachetree

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 2 * time.Second

// settle yields until cond holds, failing the test instead of hanging.
func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

// loader reports what it was handed, so the test can check the refresh context
// carries the request's values but not its cancellation.
func loader(seen *context.Context) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		if seen != nil {
			*seen = ctx
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return "reloaded", nil
	}
}

func TestPutAndGet(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		lookup  string
		wantOK  bool
		wantVal string
	}{
		{"hit", "prices", "prices", true, "v1"},
		{"miss", "prices", "quotas", false, ""},
		{"empty_key", "", "", true, "v1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCache()
			ctx, cancel := context.WithCancel(WithTenant(context.Background(), "acme"))
			defer cancel()

			c.Put(ctx, tc.key, "v1")
			got, ok := c.Get(tc.lookup)
			if ok != tc.wantOK || got != tc.wantVal {
				t.Fatalf("Get(%q) = %q, %v, want %q, %v", tc.lookup, got, ok, tc.wantVal, tc.wantOK)
			}
			if got := c.Len(); got != 1 {
				t.Errorf("Len() = %d, want 1", got)
			}
		})
	}
}

// TestRefreshOutlivesTheRequest is the core regression: the request that
// populated the entry is long gone, and the background refresh must still run.
func TestRefreshOutlivesTheRequest(t *testing.T) {
	c := NewCache()
	reqCtx, cancelReq := context.WithCancel(WithTenant(context.Background(), "acme"))
	c.Put(reqCtx, "prices", "v1")
	cancelReq() // the request finishes

	var seen context.Context
	got, err := c.Refresh("prices", loader(&seen))
	if err != nil {
		t.Fatalf("Refresh() error = %v, want nil: the entry inherited the finished request's "+
			"cancellation", err)
	}
	if got != "reloaded" {
		t.Fatalf("Refresh() = %q, want %q", got, "reloaded")
	}
	if tenant := Tenant(seen); tenant != "acme" {
		t.Fatalf("refresh context tenant = %q, want %q: the request's values were dropped", tenant, "acme")
	}
	if v, _ := c.Get("prices"); v != "reloaded" {
		t.Errorf("Get() = %q, want %q", v, "reloaded")
	}
}

func TestRefreshMiss(t *testing.T) {
	c := NewCache()
	if _, err := c.Refresh("nothing", loader(nil)); !errors.Is(err, ErrMiss) {
		t.Fatalf("Refresh() error = %v, want ErrMiss", err)
	}
}

func TestRefreshPropagatesLoaderError(t *testing.T) {
	errBackend := errors.New("pricing backend down")
	c := NewCache()
	c.Put(context.Background(), "prices", "v1")

	if _, err := c.Refresh("prices", func(context.Context) (string, error) {
		return "", errBackend
	}); !errors.Is(err, errBackend) {
		t.Fatalf("Refresh() error = %v, want %v", err, errBackend)
	}
	if v, _ := c.Get("prices"); v != "v1" {
		t.Errorf("Get() = %q, want the previous value %q", v, "v1")
	}
}

// TestCachedEntriesSurviveTheRequestStorm is the pressure test: 100_000
// requests each cache one entry and then finish. Every entry must remain
// refreshable, and the finished requests must leave nothing running.
func TestCachedEntriesSurviveTheRequestStorm(t *testing.T) {
	const requests = 100_000

	base := runtime.NumGoroutine()
	c := NewCache()

	for i := 0; i < requests; i++ {
		reqCtx, cancelReq := context.WithCancel(WithTenant(context.Background(), "acme"))
		c.Put(reqCtx, fmt.Sprintf("key-%d", i), "v1")
		cancelReq()
	}
	if got := c.Len(); got != requests {
		t.Fatalf("Len() = %d, want %d", got, requests)
	}

	settle(t, "the finished requests to release their contexts",
		func() bool { return runtime.NumGoroutine() <= base+8 })

	for _, i := range []int{0, requests / 2, requests - 1} {
		if _, err := c.Refresh(fmt.Sprintf("key-%d", i), loader(nil)); err != nil {
			t.Fatalf("Refresh(key-%d) error = %v, want nil: the cache retained the request's "+
				"cancellation", i, err)
		}
	}
}
