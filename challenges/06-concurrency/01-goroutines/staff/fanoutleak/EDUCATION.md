# Fan-Out Leak

## Intuition

An unbuffered channel is a rendezvous: the sender is not finished until a receiver has taken the value. That is a feature when the two sides are a pair, and a trap when the receiving side is allowed to give up early. Here the collector returns on the first error, and every scanner still holding a result is parked on its send for the rest of the process's life.

Nothing about this looks wrong locally. The goroutine is not deadlocked in a way the runtime will report — the runtime only panics when *all* goroutines are asleep, and the program has plenty of others. It is not garbage either: a blocked goroutine is a GC root, so its stack, its captured `repo` string and anything the scanner allocated stay reachable forever.

Sizing the buffer to the fan-out makes every send unconditionally completable. The senders finish and exit whether anyone reads or not.

## Approach

1. Give the results channel `len(repos)` slots.
2. Every goroutine's single send now fits in the buffer and returns immediately.
3. The collector's logic is untouched: it still reads exactly as many results as it needs and returns early on the first error.
4. The abandoned buffer becomes garbage as soon as the function returns, and the goroutines are gone.

## Solution

```go
// Package fanoutleak — Gopher Workplace challenge.
package fanoutleak

// scanResult is one repository's answer.
type scanResult struct {
	findings int
	err      error
}

// ScanRepos scans every repository on its own goroutine and returns the total
// number of findings. The first scanner that fails ends the run: the caller
// gets that error, and no goroutine is left behind.
//
// Examples:
//
//	ScanRepos([]string{"a", "b"}, ok)   => 2, nil
//	ScanRepos([]string{"bad"}, failing) => 0, errScan
//	ScanRepos(nil, ok)                  => 0, nil
func ScanRepos(repos []string, scan func(string) (int, error)) (int, error) {
	if len(repos) == 0 {
		return 0, nil
	}

	results := make(chan scanResult, len(repos))

	for _, repo := range repos {
		go func(repo string) {
			findings, err := scan(repo)
			results <- scanResult{findings: findings, err: err}
		}(repo)
	}

	total := 0
	for range repos {
		result := <-results
		if result.err != nil {
			return 0, result.err
		}
		total += result.findings
	}

	return total, nil
}
```

## Walkthrough

- Every table case passes with the bug in place. On the success path the collector reads all `len(repos)` results, so no sender is left waiting; on the small failure cases a handful of goroutines leak, which nothing observes.
- `TestScanReposLeavesNoGoroutines` runs 2,000 repositories with the failing one first. The collector returns on its first receive, and up to 2,000 senders park on a channel nobody will ever read again.
- The assertion polls `runtime.NumGoroutine()` with a bounded wait, so a leak is reported as a test failure rather than as a hung binary. The count never comes back down.
- With the buffered channel, all 2,000 sends complete into the buffer, every goroutine returns, and the count settles at the baseline within a few scheduler yields.

## Pitfalls

- Reading the remaining results in a drain loop after the error. It works, but it makes the caller wait for every straggler — the failure path becomes as slow as the slowest scanner.
- Using a buffer of 1, or of "some reasonable number": any fan-out larger than the buffer leaks the difference.
- `select` with a `default` on the send, which silently drops results on the success path too.
- Assuming the garbage collector cleans up blocked goroutines. It cannot: a goroutine is a root, and a leaked one keeps its entire captured environment alive.
- Concluding the fix is unnecessary because "the process restarts every deploy". A leak per failed run is a memory profile that only ever goes up.
