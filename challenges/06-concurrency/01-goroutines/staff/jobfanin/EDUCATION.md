# Job Fan-In

## Intuition

A `WaitGroup` is a debt ledger. `Add(1)` borrows, `Done()` repays, and `Wait()` blocks until the books balance. Any path out of a goroutine that does not repay leaves the ledger permanently short, and `Wait` has no timeout, no cancellation, and no diagnostic — it simply never returns.

The buggy version repays on the happy path and returns without repaying when the job is rejected. That is a whole class of bug hiding in one place: it is the *early return* that is unusual, so the release gets attached to the path the author was thinking about.

`defer wg.Done()` on the first line removes the entire class. It fires on the early return, the normal return, and while a panic unwinds.

Note also what the runtime does *not* do for you here. `fatal error: all goroutines are asleep - deadlock!` only fires when every goroutine in the process is blocked. In a server — or in a test binary with other tests running — something else is always runnable, so the hang is completely silent. That is why the test wraps the call in a bounded wait: a hang has to be turned into a failing assertion, or the evidence is just a timeout.

## Approach

1. Make `defer wg.Done()` the first statement in the goroutine.
2. Leave the early return for malformed jobs exactly as it is — it is now safe.
3. Drop the manual `wg.Done()` at the end; the defer covers it.

## Solution

```go
// Package jobfanin — Gopher Workplace challenge.
package jobfanin

import (
	"strings"
	"sync"
	"sync/atomic"
)

// RunJobs runs every job on its own goroutine and returns the total cost the
// jobs reported together with the number that were rejected as malformed. The
// function always returns: a rejected job must not strand the run.
//
// Examples:
//
//	RunJobs([]string{"a", "bb"}, cost) => 3, 0
//	RunJobs([]string{"", "ok"}, cost)  => 2, 1
//	RunJobs(nil, cost)                 => 0, 0
func RunJobs(jobs []string, cost func(string) int64) (int64, int) {
	if len(jobs) == 0 {
		return 0, 0
	}

	var total int64
	var rejected int64
	var wg sync.WaitGroup

	for _, job := range jobs {
		wg.Add(1)
		go func(job string) {
			defer wg.Done()
			if strings.TrimSpace(job) == "" {
				atomic.AddInt64(&rejected, 1)
				return
			}
			atomic.AddInt64(&total, cost(job))
		}(job)
	}

	wg.Wait()
	return total, int(rejected)
}
```

## Walkthrough

- `empty`, `single` and `all_valid` pass with the bug in place: no job takes the early return, so every `Add` is matched.
- `one_rejected` is enough to wedge it. One goroutine returns without repaying, the counter never reaches zero, and `Wait` blocks for good. The test's bounded wait converts that into a clear failure message instead of a hung binary.
- `TestRunJobsUnderLoad` is the production shape: 50,000 jobs, 50 of them malformed, and every one of those 50 is a permanent hold on the ledger.
- After the fix the counters are still updated atomically, `Wait` returns as soon as the last goroutine finishes, and the totals are exact.

## Pitfalls

- Calling `wg.Done()` on each return path by hand. It works until someone adds a third path — and the third path is always the error one.
- Registering the defer after the validation check, which leaves exactly the same gap.
- Calling `wg.Done()` twice on some path: the counter goes negative and `sync` panics with `negative WaitGroup counter`.
- Adding a timeout around `wg.Wait()` to "make it robust". That hides the leak and leaves the goroutine running anyway.
- Expecting the runtime's deadlock detector to catch this. It fires only when nothing at all is runnable, which is never true in a real service.
