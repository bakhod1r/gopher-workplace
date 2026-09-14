// Package fleetrollup — Gopher Workplace challenge.
package fleetrollup

import "sync"

// RollUpFleet asks every host in the fleet for its CPU seconds, one worker per
// slice of the fleet, and returns the fleet total together with the per-worker
// subtotals. The subtotals are only meaningful once every worker has finished
// writing its own.
//
// Examples:
//
//	RollUpFleet([]string{"a", "bb"}, 1, cpu) => 3, [3]
//	RollUpFleet(nil, 4, cpu)                 => 0, []
//	RollUpFleet(hosts, 0, cpu)               => 0, []
func RollUpFleet(hosts []string, workers int, cpu func(string) int64) (int64, []int64) {
	if len(hosts) == 0 || workers <= 0 {
		return 0, nil
	}

	chunk := (len(hosts) + workers - 1) / workers
	parts := (len(hosts) + chunk - 1) / chunk
	subtotals := make([]int64, parts)

	var wg sync.WaitGroup
	for p := 0; p < parts; p++ {
		start := p * chunk
		end := start + chunk
		if end > len(hosts) {
			end = len(hosts)
		}

		wg.Add(1)
		go func(p int, part []string) {
			defer wg.Done()
			var local int64
			for _, host := range part {
				local += cpu(host)
			}
			subtotals[p] = local
		}(p, hosts[start:end])
	}

	// CHANGE CODE BELOW THIS LINE
	var total int64
	for _, subtotal := range subtotals {
		total += subtotal
	}
	wg.Wait()
	// CHANGE CODE ABOVE THIS LINE

	return total, subtotals
}
