# Receipt Tee Split

## Intuition

The two-round `select` works because each round disables the arm it just used: take `a`, set `a = nil`, and the second round can only take `b`. The planted defect sets `a = nil` in *both* cases, so when the analytics consumer wins the first round the tee disables the archive arm instead of the analytics one — and the second round hands the same receipt to analytics again. The archive never sees it.

Because `select` picks at random when both arms are ready, this hits roughly half the receipts: analytics ends up with duplicates and the archive with gaps.

## Approach

1. Make each case nil out its own channel: `case b <- r: b = nil`.
2. Leave the rest of the tee alone — two rounds, two locals, one receipt at a time.
3. Nothing else needs to change; both consumers already own their own slice and are joined by the WaitGroup.

## Solution

```go
// Package teestarvessink — Gopher Workplace challenge.
package teestarvessink

import "sync"

// SplitReceipts streams every point-of-sale receipt to two independent
// consumers at once — the compliance archive and the revenue analytics job —
// using a tee stage that hands each receipt to both outputs before it reads
// the next one.
//
// Both returned slices hold their consumer's output in receipt order.
//
// Examples:
//
//	SplitReceipts(["r1" "r2"], archive, score) => ["arch:r1" "arch:r2"], ["score:r1" "score:r2"]
//	SplitReceipts(["r1"], archive, score)      => ["arch:r1"], ["score:r1"]
//	SplitReceipts(nil, archive, score)         => [], []
func SplitReceipts(receipts []string, archive func(string) string, score func(string) string) ([]string, []string) {
	archived := []string{}
	scored := []string{}
	if len(receipts) == 0 {
		return archived, scored
	}

	src := make(chan string)
	go func() {
		defer close(src)
		for _, r := range receipts {
			src <- r
		}
	}()

	out1 := make(chan string)
	out2 := make(chan string)
	go func() {
		defer close(out1)
		defer close(out2)
		for r := range src {
			a, b := out1, out2
			for i := 0; i < 2; i++ {
				select {
				case a <- r:
					a = nil
				case b <- r:
					b = nil
				}
			}
		}
	}()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for r := range out1 {
			archived = append(archived, archive(r))
		}
	}()
	go func() {
		defer wg.Done()
		for r := range out2 {
			scored = append(scored, score(r))
		}
	}()
	wg.Wait()

	return archived, scored
}
```

## Walkthrough

- `single_receipt` and the other small cases pass or fail depending on which arm `select` happened to pick, which is exactly the kind of flake that gets re-run rather than investigated.
- `TestSplitReceiptsFeedsBothConsumers` pushes 400 receipts through. In the broken version the analytics slice comes back with duplicated entries and the archive slice with missing ones, and the assertion prints both counts.
- With the fix, round one takes whichever consumer is ready and disables that arm; round two can only serve the other. The archive and analytics slices are then identical apart from the prefix their function adds.
- Both consumers write only their own slice and are read after `wg.Wait()`, so no lock is needed anywhere in the function.

## Pitfalls

- Sending sequentially — `out1 <- r` then `out2 <- r` — instead of the two-round `select`: correct output, but a slow archive now blocks the analytics consumer as well.
- Nil-ing the shared `out1`/`out2` variables instead of the loop-local `a`/`b`: the tee works for the first receipt and starves both consumers afterwards.
- Buffering the outputs to hide the duplication: the counts stop matching in a different way, and the ordering guarantee goes with it.
- Re-running the flaky small test until it goes green.
