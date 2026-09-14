# The Contention Report That Will Not Sit Still

## Intuition

`out[i].Waits > out[j].Waits` is a valid strict weak ordering, but its equivalence classes are large: every site sharing a wait value is "equal" as far as the sort is concerned, and `sort.Slice` is free to arrange them however its partitioning happens to. The order the report shows is then a fact about the input permutation, not about the data.

## Approach

1. Keep wait time as the primary key, descending.
2. When the wait times are equal, fall through to a key that is unique — the site name.
3. That makes the comparison a total order, so the output depends only on the *set* of sites.

## Solution

```go
if out[i].Waits != out[j].Waits {
	return out[i].Waits > out[j].Waits
}
return out[i].Name < out[j].Name
```

## Walkthrough

Rank `[{a 5} {b 5} {c 5} {d 9}]` and then the same four sites reversed. With the bug the first gives `[d a b c]` and the second `[d c b a]`: `d` is genuinely worst in both, and the three tied sites come out in whatever order the partition left them. Two captures of the same week's contention therefore produce different top-N lists.

The scale test makes it unmissable: 20000 sites spread over 8 wait levels means 2500-element ties. Ranking the list forward and reversed disagrees at position 0 — `site102503` versus `site117495`.

With the name tie-breaker, both permutations produce `[d a b c]`, and the 20000-site ranking is identical for both input orders, because for any two distinct sites the comparison now has exactly one answer.

## Pitfalls

- Switching to `sort.SliceStable`: it preserves the input order among ties, and the input order is the profile's arbitrary map-walk order — the report is stable per call and still changes between captures.
- Tie-breaking on a field that is not unique (a package name, a file): ties within ties are back to arbitrary.
- Writing `return out[i].Waits > out[j].Waits || out[i].Name < out[j].Name`: for `{a 1}` versus `{b 9}` that is true in both directions, which is not a valid ordering and can make the sort produce nonsense.
