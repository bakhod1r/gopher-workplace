# The Streaming Median That Drifts

## Intuition

The two heaps are a sorted array cut in half. `Value` reads the cut. That only lands on the true middle if the cut is in the middle, which is exactly what the size invariant `|len(lo) - len(hi)| <= 1` says. Give one side two elements of slack and the cut sits one position off — permanently, not transiently.

## Approach

1. Each `Push` puts one sample on one side, so the sizes can differ by at most two immediately after the insert.
2. The lower half is corrected when it exceeds the upper half by more than one.
3. The upper half must be corrected on the same threshold. `maxHiExcess` is the slack given to the upper half, so it must be `1`, not `2`.

## Solution

```go
maxHiExcess := 1
```

## Walkthrough

Push 4, 1, 3, 2. After 4 and 1 the state is `lo=[1]`, `hi=[4]`. Push 3: it is greater than `lo[0]=1`, so it lands in `hi`, giving `lo=[1]`, `hi=[3,4]`. The first guard does not fire; the second asks whether `2 > 1+2`, which is false, so nothing moves. Push 2: also greater than 1, so `lo=[1]`, `hi=[2,3,4]`, and `3 > 1+2` is still false. `Value` sees `len(hi) > len(lo)` and returns `hi[0] = 2`. The true median of 1,2,3,4 is 2.5.

With `maxHiExcess = 1`, the third push triggers the move: `popMin(hi)` returns 3, `lo` becomes `[3,1]` as a max-heap, `hi` becomes `[4]`. After the fourth push the halves are `lo=[2,1]`, `hi=[3,4]` and `Value` averages `2` and `3` to 2.5. Over the ascending stream 1..100000 the buggy version parks the cut one element low and reports 50000 instead of 50000.5.

## Pitfalls

- Making `Value` average `lo[0]` and `hi[0]` whenever the count is even: it papers over one case and reads garbage when the halves are two apart.
- Loosening the lower guard to `+2` as well "for symmetry": now both cuts can be off, and odd counts break too.
- Rebalancing in a loop instead of a single step: it happens to converge, but it hides the real invariant and costs an extra heap operation per push.
