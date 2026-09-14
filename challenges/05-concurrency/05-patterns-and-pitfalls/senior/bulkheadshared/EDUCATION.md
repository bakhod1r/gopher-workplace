# Tenant Export Bulkhead

## Intuition

A bulkhead is a semaphore per partition key. This code builds exactly that — one buffered channel per tenant, sized `perTenant` — and then never uses it: the job takes a second slot from the *global* semaphore instead. The map is populated, so the compiler is satisfied, and the only visible symptom is that a single loud tenant can run as many exports as the global cap allows.

That is the failure the bulkhead exists to prevent, so the defect removes the entire value of the design while leaving its shape intact.

## Approach

1. Select the semaphore for this job's tenant: `sem := bulkheads[job.Tenant]`.
2. The map is fully built before any goroutine starts, so it is read-only from here on and needs no lock.
3. Everything else stays: the global slot is taken first and released last, and each goroutine releases both slots with `defer`.

## Solution

```go
// Package bulkheadshared — Gopher Workplace challenge.
package bulkheadshared

import "sync"

// ExportJob is one tenant's report export.
type ExportJob struct {
	Tenant string
	Report string
}

// RunExports runs the export queue under two limits: a global cap on how much
// work the box does at once, and a per-tenant bulkhead so one noisy tenant
// cannot occupy every slot.
//
// Receipts come back in job order.
//
// Examples:
//
//	RunExports([{acme a} {globex b}], 4, 2, export) => ["acme/a" "globex/b"]
//	RunExports([{acme a}], 4, 2, export)            => ["acme/a"]
//	RunExports(nil, 4, 2, export)                   => []
func RunExports(jobs []ExportJob, globalLimit, perTenant int, export func(ExportJob) string) []string {
	if len(jobs) == 0 {
		return []string{}
	}
	if globalLimit < 1 {
		globalLimit = 1
	}
	if perTenant < 1 {
		perTenant = 1
	}

	global := make(chan struct{}, globalLimit)

	bulkheads := make(map[string]chan struct{})
	for _, j := range jobs {
		if _, ok := bulkheads[j.Tenant]; !ok {
			bulkheads[j.Tenant] = make(chan struct{}, perTenant)
		}
	}

	out := make([]string, len(jobs))

	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Add(1)
		global <- struct{}{}

		sem := bulkheads[job.Tenant]

		sem <- struct{}{}
		go func(i int, job ExportJob) {
			defer wg.Done()
			defer func() { <-global }()
			defer func() { <-sem }()

			out[i] = export(job)
		}(i, job)
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- Every table case passes in both versions. With a handful of jobs neither limit is reached, so the receipts and their order are identical.
- `TestRunExportsHoldsThePerTenantLimit` queues twelve jobs for one tenant with a global cap of 6 and a per-tenant cap of 2. In the broken version each job takes two slots from the same global channel, so three run at once; the injected export notices `live > 2`, opens the gate, and the recorded peak of 3 fails the assertion.
- With the fix the tenant's own semaphore admits two at a time, the gate is never opened, each pair simply waits out its 150 ms bound, and the peak stays at 2.
- Note the acquisition order — global first, then tenant — is the same for every job. A fixed order over the two semaphores is what keeps this deadlock-free.

## Pitfalls

- Creating the tenant semaphore lazily inside the loop's goroutine: concurrent map writes, and the runtime aborts the process.
- Dropping the global cap once the bulkhead works: the box is then limited only by `perTenant × number of tenants`.
- Acquiring tenant-then-global in some paths and global-then-tenant in others: a classic lock-order inversion, now with channels.
- Testing with jobs spread evenly over tenants: neither limit binds, and the bug ships.
