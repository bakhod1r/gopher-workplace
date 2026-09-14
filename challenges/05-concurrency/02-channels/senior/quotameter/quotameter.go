// Package quotameter — Gopher Workplace challenge.
package quotameter

// MeterUsage adds up a tenant's usage units until the usage stream closes or
// the billing period is ended by closing done. Usage arrives in bursts with
// quiet gaps in between, so a quiet moment is not the end of the stream.
//
// Examples:
//
//	usage 1,2,3 (closed)     => 6
//	usage 5 then done closed => 5
//	usage (closed, empty)    => 0
func MeterUsage(usage <-chan int, done <-chan struct{}) int {
	total := 0

	for {
		select {
		case units, ok := <-usage:
			if !ok {
				return total
			}
			total += units
		case <-done:
			return total
		// CHANGE CODE BELOW THIS LINE
		default:
			return total
			// CHANGE CODE ABOVE THIS LINE
		}
	}
}
