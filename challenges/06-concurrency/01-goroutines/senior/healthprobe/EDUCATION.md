# Health Prober

## Intuition

`wg.Wait()` does not mean "wait for the goroutines below". It means "block while the counter is above zero". Executed before anything has been added, it is a no-op the compiler will happily keep, and the function returns a slice that the workers are still filling in.

Barriers only work when they are downstream of the work.

## Approach

1. Start every goroutine first: `wg.Add(1)` then `go ...` for each endpoint.
2. Put the single `wg.Wait()` after the loop, immediately before the return.
3. Leave the per-index writes alone — each goroutine owns one slot.
4. The slice handed back is then final.

## Solution

```go
// Package healthprobe — Gopher Workplace challenge.
package healthprobe

import "sync"

// ProbeEndpoints fans every item out to its own goroutine and returns one error slot
// per item, in input order. The slice it returns must be complete: no goroutine
// may still be writing into it.
//
// Examples:
//
//	ProbeEndpoints([]string{"a", "b"}, ok)   => [<nil> <nil>]
//	ProbeEndpoints([]string{"bad"}, f)       => [errFailed]
//	ProbeEndpoints(nil, ok)                  => []
func ProbeEndpoints(endpoints []string, probe func(string) error) []error {
	errs := make([]error, len(endpoints))
	var wg sync.WaitGroup

	for i, item := range endpoints {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			errs[i] = probe(item)
		}(i, item)
	}

	wg.Wait()

	return errs
}
```

## Walkthrough

- Fast workers hide the bug: the goroutines often finish before the caller looks, and the slice happens to be right.
- The `must_wait_for_every_goroutine` case parks every worker, so an early return is guaranteed and observable.
- The test asserts the call has *not* returned within 200ms, then releases the workers and checks every slot is filled.
- `-race` catches the same defect on any case, because the caller reads the slice concurrently with the writers.

## Pitfalls

- Assuming `Wait` remembers goroutines started later — it only ever reads the counter.
- Adding a second `Wait` at the end and leaving the first one in place; harmless, but it hides the intent.
- Calling `Add` after `go`, which reintroduces the same race from the other direction.
- "It passes on my machine" — a scheduling race passes until the machine is busy.
