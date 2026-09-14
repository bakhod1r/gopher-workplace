# The Contention Report Reshuffles Itself Between Runs

## Intuition

The comparison decides on nanoseconds alone, so for every pair of sites with equal durations it reports "neither comes first". The order of those rows is then whatever the sorting algorithm's partitioning happens to produce — a function of the input layout rather than of the data. `sort.Slice` gives no stability guarantee, so equal rows move, and a report re-ranked after the smallest change to the capture comes back in a different arrangement.

## Approach

1. Compare on the primary key.
2. When it ties, compare on a key that is unique across sites — the site name.

## Solution

```go
sort.Slice(sites, func(i, j int) bool {
	if sites[i].Nanos != sites[j].Nanos {
		return sites[i].Nanos > sites[j].Nanos
	}
	return sites[i].Name < sites[j].Name
})
```

## Walkthrough

Three sites are enough to expose it, but only by luck: on a small slice the algorithm may well leave the ties where it found them, which is why this survives hand-written tests and only surfaces when the report is thousands of rows long. `TestRankScalesAndStaysTotallyOrdered` checks the property rather than a literal expected slice — every adjacent pair must be ordered by duration and then by name — and it re-ranks the sorted result to prove the order is a fixed point.

## Pitfalls

- Reaching for `sort.SliceStable` instead, which makes the output depend on the input order rather than on the data: the same sites collected in a different order still rank differently.
- Breaking the tie on another non-unique field, such as the block count, which narrows the problem without removing it.
- Comparing with `>=` on the primary key, which makes the comparison inconsistent — a `Less` that is true in both directions can send the sort out of range.
