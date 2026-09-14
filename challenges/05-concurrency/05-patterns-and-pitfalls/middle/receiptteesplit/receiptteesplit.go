// Package receiptteesplit — Gopher Workplace challenge.
package receiptteesplit

// SplitReceipts streams every point-of-sale receipt to two independent
// consumers at once — the compliance archive and the revenue analytics job —
// using a tee stage that hands each receipt to both output channels before it
// reads the next one.
//
// Both returned slices hold their consumer's output in receipt order. Every
// stage also selects on done, so closing done tears the whole split down and
// leaves no goroutine blocked on a send.
//
// Examples:
//
//	SplitReceipts(open done, ["r1" "r2"], archive, score) => ["arch:r1" "arch:r2"], ["score:r1" "score:r2"]
//	SplitReceipts(open done, nil, archive, score)         => [], []
//	SplitReceipts(closed done, ["r1"], archive, score)    => [], []
func SplitReceipts(done <-chan struct{}, receipts []string, archive func(string) string, score func(string) string) ([]string, []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
