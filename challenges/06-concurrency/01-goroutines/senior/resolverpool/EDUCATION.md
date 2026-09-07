# DNS Resolver Pool

## Intuition

Every value in the channel was put there by a goroutine that has now returned. The collector asks for one more than exists, and there is nobody left to answer — the runtime cannot even call it a deadlock, because other goroutines (the test's) are still runnable.

Counted fan-in has exactly one invariant: receives == sends.

## Approach

1. Note that the loop sends exactly `len(items)` values.
2. Bound the collector loop with `<`, not `<=`, so it takes exactly that many.
3. Keep the empty-input early return; a zero-length loop is already correct but the guard documents it.
4. The channel can stay unbuffered — every value is received.

## Solution

```go
// Package resolverpool — Gopher Workplace challenge.
package resolverpool

// ResolveHosts runs resolve over every item on its own goroutine and returns the
// sum of the counts each one reports. Exactly one value arrives per item, and
// the collector must take exactly that many.
//
// Examples:
//
//	ResolveHosts([]string{"aa", "b"}, length) => 3
//	ResolveHosts([]string{"x"}, length)       => 1
//	ResolveHosts(nil, length)                 => 0
func ResolveHosts(hosts []string, resolve func(string) int) int {
	if len(hosts) == 0 {
		return 0
	}

	counts := make(chan int)
	for _, item := range hosts {
		go func(item string) {
			counts <- resolve(item)
		}(item)
	}

	total := 0
	for i := 0; i < len(hosts); i++ {
		total += <-counts
	}
	return total
}
```

## Walkthrough

- `single` sends one value; the buggy loop takes it and then waits for a second that will never come.
- The test runs the call in a goroutine with a two-second bounded wait, so the hang is reported as a failure with an explanation.
- Every case fails the same way, which is the signature of an invariant break rather than a timing bug.
- With `<`, the sums match for all sizes and the call returns immediately.

## Pitfalls

- `<=` in a loop that walks a length — the most common off-by-one in Go.
- "Add a timeout to the receive" — that hides an arithmetic error behind a latency budget.
- Closing the channel from one of the producers so `range` terminates; the other producers then panic on send.
- Assuming the runtime's deadlock detector will catch it. It only fires when *every* goroutine is asleep.
