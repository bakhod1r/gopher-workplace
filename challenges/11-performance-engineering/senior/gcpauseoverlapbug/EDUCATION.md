# Total GC Pause Exceeds The Wall Clock

## Intuition

The question is how much wall-clock time was covered by at least one span. Summing lengths answers a different question — total span-time across observers — and double counts every microsecond that more than one thread reported.

## Approach

1. Walk the sorted spans carrying the current merged run `[start, end)`.
2. If the next span starts at or before `end`, extend `end` to `max(end, s.End)`; otherwise close the run, add its length, and start a new one.
3. Add the final run.

## Solution

```go
start, end := valid[0].Start, valid[0].End
for _, s := range valid[1:] {
	if s.Start > end {
		total += end - start
		start, end = s.Start, s.End
		continue
	}
	if s.End > end {
		end = s.End
	}
}
total += end - start
```

## Walkthrough

`{0,10}` and `{5,15}` cover microseconds 0 through 14 — fifteen of them — not twenty-five. `{0,100}` with `{10,20}` inside it covers a hundred: the inner span extends nothing, and taking `max` rather than assigning `s.End` is what keeps `end` at 100. Disjoint spans never trigger the merge branch, so they behave exactly as the buggy sum did, which is why the bug looks right on simple data.

## Pitfalls

- Assigning `end = s.End` unconditionally, which shrinks the run when a contained span is seen.
- Sorting only by start and then assuming ends are ordered too; they are not.
- Treating the interval as closed, `[start, end]`, which double counts the boundary microsecond when two runs meet exactly.
