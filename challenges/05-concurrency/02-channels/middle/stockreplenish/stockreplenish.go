// Package stockreplenish — Gopher Workplace challenge.
package stockreplenish

// ReplenishPipeline wires the replenishment stages into a chain: every SKU
// read from skus flows through stage 1, then stage 2, and so on, with each
// stage running in its own goroutine. The returned channel carries the fully
// processed SKUs and is closed once skus is drained and the chain is empty.
// With no stages the SKUs are forwarded unchanged.
//
// Examples:
//
//	skus: a,b stages: upper        => A B
//	skus: a   stages: upper, "x"+  => xA
//	skus: a,b stages: (none)       => a b
func ReplenishPipeline(skus <-chan string, stages ...func(sku string) string) <-chan string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
