// Package inventoryreserve — Gopher Workplace challenge.
package inventoryreserve

// ReserveStock asks the warehouse to reserve every SKU in skus, running at
// most workers reservations concurrently, and returns the reserved quantity
// for each SKU in the original order of skus. A workers value of zero or less
// means one worker. An empty skus slice returns nil.
//
// Examples:
//
//	skus: A,BB,CCC workers 2 reserve=len => [1 2 3]
//	skus: A         workers 9 reserve=len => [1]
//	skus: (none)    workers 3             => nil
func ReserveStock(skus []string, workers int, reserve func(sku string) int) []int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
