package valuekey

import (
	"context"
	"testing"
)

// foreignKey is what another package's middleware uses for its own value. It is
// a plain string, because that middleware was written by people who had never
// heard of this package.
const foreignKey = "tenant"

func TestTenantRoundTrip(t *testing.T) {
	ctx := WithTenant(context.Background(), "acme")

	got, ok := Tenant(ctx)
	if !ok || got != "acme" {
		t.Fatalf("Tenant() = (%q, %v), want (%q, true)", got, ok, "acme")
	}
}

func TestTenantMissing(t *testing.T) {
	if got, ok := Tenant(context.Background()); ok || got != "" {
		t.Fatalf("Tenant() = (%q, %v), want (\"\", false)", got, ok)
	}
}

// TestForeignMiddlewareCannotOverwriteTheTenant is the discriminator: other
// middleware decorates the same context with its own value, under a name it
// chose independently.
func TestForeignMiddlewareCannotOverwriteTheTenant(t *testing.T) {
	ctx := WithTenant(context.Background(), "acme")

	// Downstream middleware adds its own annotation.
	ctx = context.WithValue(ctx, foreignKey, "globex")

	got, ok := Tenant(ctx)
	if !ok {
		t.Fatal("Tenant() reported no tenant after unrelated middleware ran")
	}
	if got != "acme" {
		t.Fatalf("Tenant() = %q, want %q — this request now reads another customer's "+
			"tenant id", got, "acme")
	}
}

// TestForeignValueOfAnotherTypeIsIgnored covers the mirror case: the other
// package's value is not even a string.
func TestForeignValueOfAnotherTypeIsIgnored(t *testing.T) {
	ctx := context.WithValue(context.Background(), foreignKey, 42)

	if got, ok := Tenant(ctx); ok || got != "" {
		t.Fatalf("Tenant() = (%q, %v), want (\"\", false) — an unrelated value was read "+
			"as a tenant id", got, ok)
	}

	ctx = WithTenant(ctx, "acme")
	if got, ok := Tenant(ctx); !ok || got != "acme" {
		t.Fatalf("Tenant() = (%q, %v), want (%q, true)", got, ok, "acme")
	}
}

// TestNestedRequestsKeepTheirOwnTenant checks that ordinary shadowing still
// works: a sub-request may legitimately re-scope the tenant.
func TestNestedRequestsKeepTheirOwnTenant(t *testing.T) {
	outer := WithTenant(context.Background(), "acme")
	inner := WithTenant(outer, "globex")

	if got, _ := Tenant(inner); got != "globex" {
		t.Fatalf("inner Tenant() = %q, want %q", got, "globex")
	}
	if got, _ := Tenant(outer); got != "acme" {
		t.Fatalf("outer Tenant() = %q, want %q", got, "acme")
	}
}
