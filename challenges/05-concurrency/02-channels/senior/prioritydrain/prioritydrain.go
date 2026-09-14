// Package prioritydrain — Gopher Workplace challenge.
package prioritydrain

// DrainLanes drains the express and standard fulfilment lanes into one work
// list and returns when both lanes are closed and empty. Orders from either
// lane may appear in any order; nothing may be dropped and the drain must
// always terminate.
//
// Examples:
//
//	express e1 standard s1 => [e1 s1] in some order
//	express (closed) standard s1 => [s1]
//	express (closed) standard (closed) => nil
func DrainLanes(express, standard <-chan string) []string {
	var orders []string

	for express != nil || standard != nil {
		select {
		case order, ok := <-express:
			if !ok {
				// CHANGE CODE BELOW THIS LINE
				continue
				// CHANGE CODE ABOVE THIS LINE
			}
			orders = append(orders, order)
		case order, ok := <-standard:
			if !ok {
				standard = nil
				continue
			}
			orders = append(orders, order)
		}
	}

	return orders
}
