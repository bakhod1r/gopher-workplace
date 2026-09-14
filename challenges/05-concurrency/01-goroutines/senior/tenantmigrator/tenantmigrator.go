// Package tenantmigrator — Gopher Workplace challenge.
package tenantmigrator

import "sync"

// MigrateTenants runs migrate over every item concurrently and returns the counts in
// input order. The caller owns the returned slice, so it is copied out of the
// shared buffer the goroutines write into — but only once they are all done.
//
// Examples:
//
//	MigrateTenants([]string{"aa", "b"}, length) => [2 1]
//	MigrateTenants([]string{"x"}, length)       => [1]
//	MigrateTenants(nil, length)                 => []
func MigrateTenants(tenants []string, migrate func(string) int) []int {
	counts := make([]int, len(tenants))
	var wg sync.WaitGroup

	for i, item := range tenants {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			counts[i] = migrate(item)
		}(i, item)
	}

	// CHANGE CODE BELOW THIS LINE
	snapshot := append([]int(nil), counts...)
	wg.Wait()
	// CHANGE CODE ABOVE THIS LINE

	return snapshot
}
