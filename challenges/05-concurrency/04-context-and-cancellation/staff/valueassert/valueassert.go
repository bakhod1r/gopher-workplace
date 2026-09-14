// Package valueassert — Gopher Workplace challenge.
package valueassert

import "context"

// Role is the caller's authorisation level, carried on the request context by
// the auth middleware.
type Role string

// Roles recognised by the service.
const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
	// RoleAnonymous is the role of a request the auth middleware did not
	// annotate — health checks, the metrics endpoint, and anything that arrived
	// before auth ran.
	RoleAnonymous Role = "anonymous"
)

type roleKey struct{}

// WithRole returns a context carrying role.
func WithRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, roleKey{}, role)
}

// RoleOf reports the caller's role, or RoleAnonymous when the request carries
// none.
//
// This runs on every request, including the ones auth never touched and the
// ones where a test double or an older middleware version put something else
// under the key. It must classify — never panic: a panic here is a 500 on the
// health endpoint, which takes the instance out of the load balancer.
//
// Examples:
//
//	RoleOf(WithRole(ctx, RoleAdmin))  => RoleAdmin
//	RoleOf(context.Background())      => RoleAnonymous
func RoleOf(ctx context.Context) Role {
	// CHANGE CODE BELOW THIS LINE
	return ctx.Value(roleKey{}).(Role)
	// CHANGE CODE ABOVE THIS LINE
}
