package valueassert

import (
	"context"
	"testing"
)

func TestRoleRoundTrip(t *testing.T) {
	for _, want := range []Role{RoleAdmin, RoleViewer} {
		if got := RoleOf(WithRole(context.Background(), want)); got != want {
			t.Fatalf("RoleOf() = %q, want %q", got, want)
		}
	}
}

// TestMissingRoleIsAnonymous is the discriminator: the health endpoint arrives
// without ever passing through auth.
func TestMissingRoleIsAnonymous(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RoleOf panicked on a request with no role (%v) — that is a 500 on "+
				"the health endpoint and the instance leaves the load balancer", r)
		}
	}()

	if got := RoleOf(context.Background()); got != RoleAnonymous {
		t.Fatalf("RoleOf() = %q, want %q", got, RoleAnonymous)
	}
}

// TestForeignValueUnderTheKeyIsAnonymous covers a test double or an older
// middleware storing something of another type.
func TestForeignValueUnderTheKeyIsAnonymous(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RoleOf panicked on a value of an unexpected type (%v)", r)
		}
	}()

	ctx := context.WithValue(context.Background(), roleKey{}, "admin") // a plain string
	if got := RoleOf(ctx); got != RoleAnonymous {
		t.Fatalf("RoleOf() = %q, want %q — an unrecognised value must not be trusted as "+
			"a role", got, RoleAnonymous)
	}

	ctx = context.WithValue(context.Background(), roleKey{}, 42)
	if got := RoleOf(ctx); got != RoleAnonymous {
		t.Fatalf("RoleOf() = %q, want %q", got, RoleAnonymous)
	}
}

// TestNilValueIsAnonymous covers middleware that stored an explicit nil.
func TestNilValueIsAnonymous(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RoleOf panicked on a nil value (%v)", r)
		}
	}()

	ctx := context.WithValue(context.Background(), roleKey{}, nil)
	if got := RoleOf(ctx); got != RoleAnonymous {
		t.Fatalf("RoleOf() = %q, want %q", got, RoleAnonymous)
	}
}

// TestDerivedContextsKeepTheRole checks the value still travels down the tree.
func TestDerivedContextsKeepTheRole(t *testing.T) {
	ctx := WithRole(context.Background(), RoleViewer)
	child, cancel := context.WithCancel(ctx)
	defer cancel()

	if got := RoleOf(child); got != RoleViewer {
		t.Fatalf("RoleOf(child) = %q, want %q", got, RoleViewer)
	}
}
