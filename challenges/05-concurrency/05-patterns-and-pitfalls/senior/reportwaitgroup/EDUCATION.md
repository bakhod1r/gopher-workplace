# Report Section Builder

## Intuition

`sync.WaitGroup` has three calls and they only work as a set: `Add` says how much work exists, `Done` marks a piece finished, and `Wait` blocks until the count is back to zero. Here the first two are present and the third is missing, so the launch loop finishes and the function returns immediately — with the renderers still running.

The result is doubly wrong. The slice comes back full of empty strings, and the caller is now reading memory that five hundred goroutines are concurrently writing, which is a data race in the formal sense: `-race` will report it.

## Approach

1. Add `wg.Wait()` after the launch loop, inside the marked region.
2. Keep `wg.Add(1)` in the loop *before* `go` — adding from inside the goroutine would let `Wait` observe a zero counter and return too early.
3. Nothing else changes: each goroutine owns `out[i]`, so with the join in place the ordered result needs no lock.

## Solution

```go
// Package reportwaitgroup — Gopher Workplace challenge.
package reportwaitgroup

import "sync"

// BuildReport renders every section of a report concurrently and returns the
// rendered sections in report order. Each section owns its own slot, so the
// renderers need no lock — but the caller may only read the slice once every
// renderer has finished writing to it.
//
// Examples:
//
//	BuildReport(["intro" "sales"], render) => ["html:intro" "html:sales"]
//	BuildReport(["solo"], render)          => ["html:solo"]
//	BuildReport(nil, render)               => []
func BuildReport(sections []string, render func(string) string) []string {
	if len(sections) == 0 {
		return []string{}
	}

	out := make([]string, len(sections))

	var wg sync.WaitGroup
	for i, section := range sections {
		wg.Add(1)
		go func(i int, section string) {
			defer wg.Done()
			out[i] = render(section)
		}(i, section)
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- The small table cases are a coin toss that usually lands the right way up: with two sections the goroutines are often scheduled before the caller compares the slice, so the test passes and the defect hides. That is what makes missing joins so durable in a codebase.
- `TestBuildReportWaitsForEverySection` renders 500 sections. The launch loop returns long before the renderers do, and the test reports exactly how many slots were still blank.
- `-race` gives the second, unambiguous signal: the caller reads `out` while goroutines write it, and the detector prints both stacks.
- With `wg.Wait()` in place, the counter reaches 500 during the loop and only drops to zero after the last `Done`, so every write is complete *and* visible before the slice is returned.

## Pitfalls

- Replacing the join with a sleep "long enough for the renderers": the blanks disappear, the race does not.
- `wg.Add(len(sections))` before the loop: equally correct, and it breaks the moment somebody adds a `continue` that skips a section without a matching `Done`.
- Calling `wg.Add(1)` inside the goroutine instead: `Wait` can then run against a counter that is still zero and return immediately — the same bug wearing a different hat, and `go vet` will say so.
- Passing the WaitGroup by value into the goroutine: each goroutine decrements its own copy and `Wait` never returns.
