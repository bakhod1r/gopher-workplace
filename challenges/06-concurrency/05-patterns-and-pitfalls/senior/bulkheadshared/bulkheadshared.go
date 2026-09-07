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

		// CHANGE CODE BELOW THIS LINE
		sem := global
		// CHANGE CODE ABOVE THIS LINE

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
