// Package checkoutsplitter — Gopher Workplace challenge.
package checkoutsplitter

// Order is one checkout order awaiting fulfilment.
type Order struct {
	ID      string
	Express bool
}

// SplitByPriority routes a checkout stream onto two lanes so the express
// fulfilment workers never queue behind standard orders. Both returned
// channels are closed once orders is drained, and each lane keeps the arrival
// order of its own orders. The two lanes must be consumed concurrently.
//
// Examples:
//
//	orders: (o1,express),(o2,standard),(o3,express) => express: o1 o3 | standard: o2
//	orders: (o1,standard)                           => express: none | standard: o1
//	orders: (none)                                  => both lanes empty and closed
func SplitByPriority(orders <-chan Order) (express, standard <-chan Order) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
