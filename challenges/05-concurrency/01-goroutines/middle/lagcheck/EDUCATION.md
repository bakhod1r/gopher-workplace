# Lag Check

## Intuition

A reduction under concurrency is a trap: `if v > best { best = v }` from many goroutines needs a lock, and even with the lock the tie is decided by arrival order. Collect first, decide second — and do the deciding in one goroutine, where "first" and "smallest name" mean something stable.

## Approach

1. Guard the empty cases up front.
2. `peaks := make([]int, len(replicas))` for the outer level.
3. Replica goroutine: allocate `readings := make([]int, samples)`, spawn a goroutine per sample writing its own index.
4. `inner.Wait()`, then take the max of `readings`, seeded with `readings[0]`, into `peaks[i]`.
5. After `wg.Wait()`, scan `peaks` from index 1: greater wins; equal with a smaller name wins.

## Solution

```go
// Package lagcheck — Gopher Workplace challenge.
package lagcheck

import "sync"

func WorstReplica(replicas []string, samples int, sample func(replica string, i int) int) (string, int) {
	if len(replicas) == 0 || samples <= 0 {
		return "", 0
	}

	peaks := make([]int, len(replicas))
	var wg sync.WaitGroup
	for i, replica := range replicas {
		wg.Add(1)
		go func(i int, replica string) {
			defer wg.Done()
			readings := make([]int, samples)
			var inner sync.WaitGroup
			for s := 0; s < samples; s++ {
				inner.Add(1)
				go func(s int) {
					defer inner.Done()
					readings[s] = sample(replica, s)
				}(s)
			}
			inner.Wait()
			peak := readings[0]
			for _, r := range readings[1:] {
				if r > peak {
					peak = r
				}
			}
			peaks[i] = peak
		}(i, replica)
	}
	wg.Wait()

	worst := 0
	for i := 1; i < len(replicas); i++ {
		switch {
		case peaks[i] > peaks[worst]:
			worst = i
		case peaks[i] == peaks[worst] && replicas[i] < replicas[worst]:
			worst = i
		}
	}
	return replicas[worst], peaks[worst]
}
```

## Walkthrough

- `peak_comes_from_a_spike` gives `eu-1` a low steady lag and one 5000 ms spike on the last sample; judging by the peak, not the first or average reading, makes it the worst replica.
- `tie_breaks_lexicographically` lists `us-1` first but returns `eu-1`, because equal peaks are broken by name.
- `negative_lag_readings` returns `-5`: seeding the reduction from `readings[0]` and `peaks[0]` is what keeps a phantom zero out of the comparison.
- `zero_samples` returns before any goroutine exists, which the zero call count proves.
- `single_replica` exercises the `readings[1:]` slice on a four-element buffer and the outer loop that never runs.

## Pitfalls

- `peak := 0` instead of `readings[0]`: every all-negative replica reports 0 and the tie rule picks the wrong node.
- Reducing across replicas inside the goroutines with a shared `best` — a race, and a scheduler-dependent tie.
- Sharing one `readings` buffer across replicas, which mixes samples from different nodes.
- Slicing `readings[1:]` without the `samples > 0` guard, which panics on an empty buffer.
