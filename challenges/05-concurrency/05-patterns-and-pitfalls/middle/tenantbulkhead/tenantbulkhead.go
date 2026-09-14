// Package tenantbulkhead — Gopher Workplace challenge.
package tenantbulkhead

import "context"

// ExportJob is one tenant's report export waiting for a worker.
type ExportJob struct {
	Tenant string
	Report string
}

// RunExports runs every export job concurrently, but gives each tenant its own
// bulkhead: at most perTenant of that tenant's jobs may run at the same time.
// One noisy tenant can therefore never starve the others, because its jobs
// queue behind its own semaphore rather than the shared pool.
//
// Results come back in job order. The first export error cancels the rest and
// is returned with a nil slice. A perTenant below 1 is treated as 1.
//
// Examples:
//
//	RunExports(live ctx, 4 jobs across 2 tenants, 1, export) => 4 receipts in order
//	RunExports(live ctx, jobs with "bad" report, 2, export)  => errExport
//	RunExports(cancelled ctx, jobs, 2, export)               => context.Canceled
func RunExports(ctx context.Context, jobs []ExportJob, perTenant int, export func(context.Context, ExportJob) (string, error)) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
