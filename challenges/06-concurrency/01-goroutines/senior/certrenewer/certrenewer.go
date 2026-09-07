// Package certrenewer — Gopher Workplace challenge.
package certrenewer

// RenewCerts runs renew over every item on its own goroutine and returns the
// sum of the counts each one reports. Exactly one value arrives per item, and
// the collector must take exactly that many.
//
// Examples:
//
//	RenewCerts([]string{"aa", "b"}, length) => 3
//	RenewCerts([]string{"x"}, length)       => 1
//	RenewCerts(nil, length)                 => 0
func RenewCerts(domains []string, renew func(string) int) int {
	if len(domains) == 0 {
		return 0
	}

	counts := make(chan int)
	for _, item := range domains {
		go func(item string) {
			counts <- renew(item)
		}(item)
	}

	total := 0
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i <= len(domains); i++ {
		total += <-counts
	}
	// CHANGE CODE ABOVE THIS LINE
	return total
}
