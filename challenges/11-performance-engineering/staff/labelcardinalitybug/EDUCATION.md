# One Deploy Added Forty Million Time Series

## Intuition

`admitted` is maintained correctly and compared against nothing. Counting how far over budget you are is not a budget. The decision has to be made at the moment a label value is about to become a new key: either it takes one of the remaining slots, or its samples go to the shared series.

## Approach

1. Look the label up first — an already admitted key is unaffected by the budget.
2. On a first sighting, check the budget before creating the key.
3. Over budget, rewrite the key to `Other`; under it, take a slot.

## Solution

```go
key := s.Label
if _, seen := out[key]; !seen {
	if admitted >= MaxSeries {
		key = Other
	} else {
		admitted++
	}
}
```

`Other` itself is admitted through the same path, so the map settles at `MaxSeries+1` entries at most and stays there for any input.

## Walkthrough

The buggy version passes every test written from a fixture, because a fixture has a handful of label values and stays under the budget by accident. `MaxSeries` is declared, `Other` is declared, and a counter is kept — the code has the shape of a capped aggregator without the comparison that caps it. `TestAggregateStaysBoundedUnderUnboundedLabels` is the test that separates them: half a million distinct labels must still produce nine series.

## Pitfalls

- Checking `len(out) >= MaxSeries` instead of the admitted count. Once `Other` is in the map it occupies a slot, and the limit shifts by one depending on the order the input arrived in.
- Folding by dropping the sample. The breakdown is what the budget sacrifices; the totals have to survive, or the request rate changes whenever cardinality does.
- Capping at query time rather than ingest. The series have already been created and paid for by then.
