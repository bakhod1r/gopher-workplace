// Package detachwrite — Gopher Workplace challenge.
package detachwrite

import (
	"context"
	"time"
)

// FlushAudit writes the audit record for a request that has just finished.
//
// The audit write is *not* part of the request: the response has already been
// sent, and the client hanging up — or the handler's own deadline passing — must
// not skip the record. Regulators do not accept "the client disconnected" as a
// reason for a missing audit entry.
//
// It is still bounded work: the write gets its own budget, and it must keep the
// request's values (tenant, trace id) so the record can be attributed.
//
// Examples:
//
//	ctx cancelled, then FlushAudit(ctx, budget, write)  => write still runs
func FlushAudit(ctx context.Context, budget time.Duration, write func(ctx context.Context) error) error {
	// CHANGE CODE BELOW THIS LINE
	auditCtx, cancel := context.WithTimeout(ctx, budget)
	// CHANGE CODE ABOVE THIS LINE
	defer cancel()

	return write(auditCtx)
}
