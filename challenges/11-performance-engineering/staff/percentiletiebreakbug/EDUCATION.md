# The Same Capture Names A Different p99 Symbol Every Time

## Intuition

Returning 0 from a comparator does not mean "keep these where they are" — it means "I do not care". `slices.SortFunc` uses pdqsort, which is not stable, so rows the comparator calls equal are placed wherever the partitioning happens to put them. With a thousand rows sharing one sample value, the row sitting at the percentile index is chosen by the sort's internal bookkeeping rather than by any rule the report can state.

## Approach

1. Compare by `Value` first, and return that result when it is non-zero.
2. When the values are equal, fall through to a second key that is unique: the name.

## Solution

```go
if c := cmp.Compare(a.Value, b.Value); c != 0 {
	return c
}
return cmp.Compare(a.Name, b.Name)
```

The comparator now returns 0 only for rows that are genuinely interchangeable, so the sorted order — and therefore the row at any index — is a function of the input multiset alone.

## Walkthrough

The buggy comparator is correct about everything the report is nominally ranking on: values come out ascending, and the percentile arithmetic is untouched. Every test that checks the value at a percentile passes. `TestPercentileRowBreaksTiesByName` pins the missing half by constructing a block of six rows at value 5 and asserting the name; `TestPercentileRowIsOrderIndependent` pins the property that actually failed in production — rotating the input must not change the answer.

## Pitfalls

- Reaching for a stable sort instead. Stability makes the result a function of the input *order*, which is not the same as making it a function of the input.
- Tie-breaking on a field that is itself not unique, which narrows the window without closing it.
- Sorting the caller's slice in place to save the copy: the caller's order then depends on which queries ran before.
