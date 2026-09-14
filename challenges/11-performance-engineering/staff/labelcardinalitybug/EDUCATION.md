# The Label Map With No Cardinality Cap

## Intuition

`c.counts[label]++` is a single expression that does two very different things: it increments an existing bucket, or it creates a new one. The limit field exists to allow only the first of those once the map is full, and nothing in `Observe` ever consults it. So the map's size is bounded by the number of distinct strings the caller can produce, which for a request id is unbounded.

The comma-ok form is the only way to separate the two cases before committing to the write.

## Approach

1. Read the key with the comma-ok form to learn whether it is already tracked.
2. If it is not tracked and the map has already reached the limit, count the observation under `OverflowLabel` and return.
3. Otherwise increment the label's own bucket as before.

## Solution

```go
if _, ok := c.counts[label]; !ok && len(c.counts) >= c.limit {
	c.counts[OverflowLabel]++
	return
}
c.counts[label]++
```

## Walkthrough

`TestHighCardinalityStaysBounded` builds a counter with a limit of 100, records 1000 observations each of `get` and `put`, then floods it with 100000 distinct `req-N` labels. With the bug, `Distinct` comes back 100002. With the fix, `get` and `put` take two buckets, the first 98 request ids take the rest of the limit, and the remaining 99902 observations land in `__other__` — `Distinct` is 101, and `Total` is still 102000. `Top(2)` reports `__other__` at 99902 and then `get` at 1000, tie-broken ahead of `put` by name.

## Pitfalls

- Returning early without counting anything when the map is full: `Total` then no longer matches the sum of the buckets, and the overflow test catches it.
- Checking `len(c.counts) >= c.limit` alone, without the comma-ok read: an already tracked hot label stops being counted the moment the counter fills.
- Evicting the smallest bucket to make room: that is a different (and much more expensive) policy, and it still lets an adversarial caller churn every bucket out of the map.
