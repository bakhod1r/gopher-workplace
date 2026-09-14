// Package quotacollector — Gopher Workplace challenge.
package quotacollector

import "sync"

// Report is one shard's answer for a tenant's quota usage.
type Report struct {
	Tenant string
	Used   int64
	Err    error
}

// Collect asks every shard for its slice of each tenant's usage and returns the
// totals, plus the first error any shard reported.
//
// A shard failing is normal — they are rebalanced and restarted constantly — and
// the totals from the healthy shards are still wanted: the quota service uses
// them to decide whether the tenant is anywhere near its limit.
//
// Every shard goroutine must be released, whatever the answers are: this runs
// once per quota check, on a schedule, forever.
//
// Examples:
//
//	3 shards report 10, 20, 30 for "acme"  => 60
func Collect(shards int, ask func(shard int) Report) (map[string]int64, error) {
	reports := make(chan Report)

	var wg sync.WaitGroup
	for shard := 0; shard < shards; shard++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reports <- ask(shard)
		}()
	}
	go func() {
		wg.Wait()
		close(reports)
	}()

	totals := make(map[string]int64)
	var firstErr error

	// CHANGE CODE BELOW THIS LINE
	for report := range reports {
		if report.Err != nil {
			return totals, report.Err
		}
		totals[report.Tenant] += report.Used
	}
	// CHANGE CODE ABOVE THIS LINE

	return totals, firstErr
}
