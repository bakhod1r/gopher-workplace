# Video Transcoder

## Intuition

The loop overwrites one struct and hands every goroutine a reference to it. The parent keeps looping while the workers read, so by the time they run, that struct usually holds the *last* clip — and all reports describe it.

Go 1.22 made loop variables per-iteration, which fixes the classic `for` capture bug. It does not help here: this variable was hoisted out of the loop deliberately, and hoisted state is shared state.

## Approach

1. Delete the hoisted variable.
2. Pass `i` and the clip into the goroutine as parameters.
3. Build the report from those parameters inside the goroutine, so nothing is shared.
4. Each goroutine still writes exactly one slot, so no lock is needed.

## Solution

```go
// Package videotranscoder — Gopher Workplace challenge.
package videotranscoder

import "sync"

// Report is one finished unit of work: which input produced it and how much it
// weighed.
type Report struct {
	Name  string
	Count int
}

// TranscodeClips runs transcode over every item concurrently and returns one Report
// per item, in input order. Report i must describe item i.
//
// Examples:
//
//	TranscodeClips([]string{"aa", "b"}, length) => [{aa 2} {b 1}]
//	TranscodeClips([]string{"x"}, length)       => [{x 1}]
//	TranscodeClips(nil, length)                 => []
func TranscodeClips(clips []string, transcode func(string) int) []Report {
	reports := make([]Report, len(clips))
	var wg sync.WaitGroup

	for i, item := range clips {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			reports[i] = Report{Name: item, Count: transcode(item)}
		}(i, item)
	}

	wg.Wait()
	return reports
}
```

## Walkthrough

- The test's work function is a barrier: no goroutine returns until all of them have arrived, so the fan-out really is simultaneous.
- With the shared struct, all of them then read a name the parent finished writing — the last clip — and the report at index 0 names the wrong one.
- `-race` reports the same thing structurally: concurrent write (parent) and read (worker) of one field.
- With per-goroutine parameters each report is derived only from its own arguments, and order is preserved by the index.

## Pitfalls

- "Go 1.22 fixed loop capture" — it fixed the loop *variable*, not variables you hoist yourself.
- Locking the shared struct: the race goes away, the wrong values do not.
- Copying into the slot before the work runs, which just moves the stale read earlier.
- Reusing one scratch buffer across goroutines for the same reason — same defect, different type.
