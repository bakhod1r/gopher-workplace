// Package replicaprobe — Gopher Workplace challenge.
package replicaprobe

import "sync"

// Probe measures one replica and returns its lag in milliseconds.
type Probe func(replica int) int

// Lags probes every replica concurrently and returns one lag per replica, in
// replica order: Lags(rs, p)[i] is the lag of rs[i]. The failover controller
// indexes the result by replica position, so both the length and the order are
// part of the contract.
//
// Examples:
//
//	Lags([]int{7, 8, 9}, func(r int) int { return r })  => [7 8 9]
func Lags(replicas []int, probe Probe) []int {
	// CHANGE CODE BELOW THIS LINE
	out := make([]int, 0, len(replicas))

	var wg sync.WaitGroup
	for _, replica := range replicas {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out = append(out, probe(replica))
		}()
	}
	wg.Wait()

	return out
	// CHANGE CODE ABOVE THIS LINE
}
