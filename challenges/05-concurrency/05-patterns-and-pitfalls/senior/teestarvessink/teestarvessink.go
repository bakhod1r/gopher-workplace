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
				// CHANGE CODE BELOW THIS LINE
				select {
				case a <- r:
					a = nil
				case b <- r:
					a = nil
				}
				// CHANGE CODE ABOVE THIS LINE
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
