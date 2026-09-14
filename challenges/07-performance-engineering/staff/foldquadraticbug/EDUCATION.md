# The Fold That Rescanned Everything It Had Folded

## Intuition

`Add` is correct and slow: to find out whether it has seen a key before, it walks every row folded so far. Sample number k does k comparisons, so folding n samples does about n²/2 of them. The `index` map is maintained on every insert and never consulted — the data structure that would make this O(1) is already there and simply unused.

## Approach

1. Ask the index whether the key already has a row.
2. If it does, add into that row and return; count one comparison, not one per row.
3. If it does not, fall through to the existing insert path, which appends the row and records its position.

## Solution

```go
if i, ok := f.index[key]; ok {
	f.Comparisons++
	f.rows[i].Nanos += nanos
	return
}
```

## Walkthrough

`TestComparisonsAreLinearOnDistinctKeys` adds 20000 distinct keys. With the bug, sample k scans all k existing rows and matches none, so the counter finishes at 0+1+...+19999 = 199990000 — five orders of magnitude past the 80000 budget. With the fix, every sample is one failed map lookup and zero counted comparisons, so the counter reads 0.

`TestComparisonsAreLinearOnRepeatedKeys` shows the same shape when the rows stop growing: 20000 samples over 4000 keys still scans an average of 2000 rows per sample, about 40000000 comparisons, while the fixed version counts exactly the 16000 samples that hit an existing row. The rows, the order and `Total` are identical in both versions — only the counter separates them, which is why the three correctness tests pass with the bug in place.

## Pitfalls

- Sorting the rows and binary-searching them: O(log n) per sample instead of O(1), and it destroys the first-seen order the flamegraph renderer depends on.
- Replacing the slice with a plain map: lookups get fast, but `Rows` can no longer return a stable order without sorting on every call.
- Scanning backwards from the newest row "because hot stacks repeat": still O(n) in the worst case, and profiles are not ordered by locality.
