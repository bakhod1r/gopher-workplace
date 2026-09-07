# Fleet Rollup

## Intuition

Two goroutines can only exchange data through a happens-before edge, and a `WaitGroup` provides exactly one: every `Done` happens before the `Wait` that observes the counter reaching zero. Read the shared state before that `Wait` and there is no edge at all — the read is concurrent with the writes, which is a data race, and a racy program has no defined behaviour.

What makes this one dangerous in production is the shape of the failure. The subtotals that have not been written yet read as `0`, so the report is not obviously broken; it is a plausible number that is slightly too low. On a small fleet the workers usually finish before the summing loop gets there and the number is right, which is exactly the wrong lesson to learn from a green test.

The writes themselves are fine: distinct indices of a slice are distinct memory, and no lock is needed for them. The only thing wrong is the order of two statements.

## Approach

1. `wg.Wait()` first.
2. Sum the subtotals after it.

## Solution

```go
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

	wg.Wait()

	var total int64
	for _, subtotal := range subtotals {
		total += subtotal
	}

	return total, subtotals
}
```

## Walkthrough

- `single_worker` and the small cases pass with the bug in place often enough to look green: with one part the summing loop reads one slot, and the goroutine has usually written it — usually.
- `TestRollUpFleetUnderLoad` rolls up 200,000 hosts. The total comes back low, and the test also checks that the subtotals add up to the reported total, so a run that reads a torn mixture is caught from both directions.
- Under `-race` the diagnosis is immediate and precise: a read of `subtotals[p]` by the calling goroutine racing the worker's write, with both stacks printed.
- Moving `wg.Wait()` above the loop is the entire fix. The worker code did not need to change: each `subtotals[p]` has exactly one writer, and `Done` → `Wait` orders all of them before the caller's read.

## Pitfalls

- Making the subtotals atomic to silence `-race`. The reads are then race-free and still too early — you have hidden the detector's message without fixing the logic.
- Adding a mutex around the summing loop. The workers do not take that mutex, so it orders nothing.
- Summing inside each worker into a shared `total` instead. That works with an atomic add, but it throws away the per-worker subtotals the report needs.
- Assuming "the goroutines are fast, they will have finished". That is a scheduling assumption, and it is the assumption the race detector exists to refute.
- Returning `subtotals` alongside a total computed differently. If they can disagree, one of them is wrong, and the test checks that they agree.
