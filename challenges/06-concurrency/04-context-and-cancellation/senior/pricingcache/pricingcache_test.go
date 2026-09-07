package pricingcache

import (
	"context"
	"errors"
	"testing"
)

// sharedKey is the plain string key an unrelated middleware in the same request
// path also writes to. Nothing this package stores may be visible under it.
var sharedKey = "tenant"

func TestPriceCacheKey(t *testing.T) {
	cases := []struct {
		name    string
		ctx     context.Context
		sku     string
		want    string
		wantErr error
	}{
		{"tenant_on_context", WithTenant(context.Background(), "acme"), "SKU-1", "acme/SKU-1", nil},
		{"other_tenant", WithTenant(context.Background(), "globex"), "SKU-1", "globex/SKU-1", nil},
		{"nested_tenant_wins", WithTenant(WithTenant(context.Background(), "acme"), "globex"), "SKU-9", "globex/SKU-9", nil},
		{"no_tenant", context.Background(), "SKU-1", "", ErrNoTenant},
		{"foreign_value_only", context.WithValue(context.Background(), sharedKey, "globex"), "SKU-1", "", ErrNoTenant},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PriceCacheKey(tc.ctx, tc.sku)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PriceCacheKey() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("PriceCacheKey() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTenant(t *testing.T) {
	t.Run("round_trip", func(t *testing.T) {
		id, ok := Tenant(WithTenant(context.Background(), "acme"))
		if !ok || id != "acme" {
			t.Errorf("Tenant() = %q, %v; want %q, true", id, ok, "acme")
		}
	})

	t.Run("no_tenant", func(t *testing.T) {
		if id, ok := Tenant(context.Background()); ok {
			t.Errorf("Tenant() = %q, true; want \"\", false", id)
		}
	})

	t.Run("tenant_is_not_written_to_the_shared_namespace", func(t *testing.T) {
		ctx := WithTenant(context.Background(), "acme")
		if v := ctx.Value(sharedKey); v != nil {
			t.Errorf("tenant leaked into the shared string key %q as %v; want nothing there", sharedKey, v)
		}
	})

	t.Run("foreign_value_is_not_a_tenant", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), sharedKey, "globex")
		if id, ok := Tenant(ctx); ok {
			t.Errorf("Tenant() = %q, true on another package's value; want \"\", false", id)
		}
	})
}
