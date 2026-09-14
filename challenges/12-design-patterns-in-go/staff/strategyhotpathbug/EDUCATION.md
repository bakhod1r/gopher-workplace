# Boxing Every Event

## Intuition

Two things happen per event, and only one of them is needed. `s.Score(v)` is an
interface method call: it costs an indirect jump and no memory. Appending that
`int` to a `[]any` converts it to an interface value, and because the box is stored
in a slice that outlives the iteration, it has to live on the heap. One allocation
per event, plus one for the slice — exactly the 8193 the profile reported.

Small integers (0–255) come from a runtime cache and would hide the effect, which is
why the test uses values from 1000 up.

## Approach

1. Delete the intermediate `[]any` entirely.
2. Accumulate into `total` inside the single loop.
3. The interface call stays exactly as it was — it was never the cost.

## Solution

```go
func Total(values []int, s Scorer) int {
	if s == nil {
		return 0
	}
	total := 0
	for _, v := range values {
		total += s.Score(v)
	}
	return total
}
```

## Walkthrough

At 8192 events the buggy version reports 8193 allocations; the fixed one reports 0.
Nothing about the strategy changed — `Weight` and `Clamp` are still called through
`Scorer`, and the pipeline can still swap them at run time. What went away is the
list nobody needed: summation is associative, so the fold can run as the values are
produced.

## Pitfalls

- Blaming the interface and rewriting `Total` with a type switch on `Weight`/`Clamp`.
  It removes the pattern, costs the same, and breaks every other `Scorer`.
- Keeping the intermediate slice but typing it `[]int`: linear memory instead of
  linear allocations — better, and still one allocation that grows with the batch.
- Reusing a package-level `[]any` scratch buffer to "avoid the allocation": the
  boxes still allocate, and the buffer is now shared across goroutines.
- Using `sync.Pool` for the scratch slice, which hides the boxing cost behind a
  more complicated lifetime.
- Testing at one batch size and concluding the cost is constant.
