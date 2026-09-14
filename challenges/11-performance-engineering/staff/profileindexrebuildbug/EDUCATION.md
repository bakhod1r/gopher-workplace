# Rendering A Capture Takes Minutes And The Map Is Built Every Time

## Intuition

The index already tracks whether it is out of date: `Add` sets `stale`. Nothing reads it. `Lookup` rebuilds unconditionally, which is always correct and costs one full pass over the rows per query — `n` lookups over `n` rows is `n²` map insertions.

## Approach

1. Rebuild only when the rows have changed since the last build.
2. Leave `build` to clear the flag, so a mutation after a build re-arms it.

## Solution

```go
if ix.stale {
	ix.build()
}
```

`NewIndex` starts `stale: true`, so the first lookup still builds; `Add` sets it again, so a lookup after a mutation rebuilds exactly once.

## Walkthrough

Nothing here returns a wrong answer, which is why this shape survives review and a full test suite. The only evidence is the shape of the cost curve and a profile dominated by map construction. `TestRepeatedLookupsBuildTheIndexOnce` pins the mechanism by counting builds, `TestLookupScales` pins the consequence at two hundred thousand rows, and `TestLookupSeesRowsAddedAfterAnEarlierLookup` guards the correctness the rebuild was accidentally providing.

## Pitfalls

- Caching without invalidating: building once in `NewIndex` and never again makes every row added later invisible.
- Treating a nil map as the staleness signal, which cannot express "rebuilt once, then mutated".
- Mutating rows through an accessor that does not set the flag — every write path has to mark the derived state stale.
