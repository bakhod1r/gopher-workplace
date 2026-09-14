# Two Label Combinations Share One Row

## Intuition

A key built by gluing fields together is only unique if no field boundary can be forged. Without a delimiter, `("ab","c")` and `("a","bc")` both produce `abc`.

## Approach

1. Write the delimiter before every value except the first.

## Solution

```go
if sb.Len() > 0 {
	sb.WriteByte('|')
}
sb.WriteString(s.Labels[k])
```

Writing the separator on every iteration after the first — tracked by an index rather than by `sb.Len()` — is equally correct, and safer when the first label value can itself be empty.

## Walkthrough

With the bug both samples in example 2 hash to `abc`, so the map holds one entry with total 3 and the report shows a single fabricated combination. The grand total is unchanged, which is exactly why nobody notices until someone tries to filter on one of the two real combinations and finds it gone.

## Pitfalls

- Choosing a separator that can appear inside a label value — the collision comes straight back.
- Iterating the sample's label map instead of the requested `keys`: map order is randomised, so the key differs run to run.
- Skipping samples that lack a label instead of grouping them under the empty value, which quietly drops their weight from the total.
