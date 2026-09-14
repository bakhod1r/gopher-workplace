// Package resolverpool — Gopher Workplace challenge.
package resolverpool

// ResolveHosts runs resolve over every item on its own goroutine and returns the
// sum of the counts each one reports. Exactly one value arrives per item, and
// the collector must take exactly that many.
//
// Examples:
//
//	ResolveHosts([]string{"aa", "b"}, length) => 3
//	ResolveHosts([]string{"x"}, length)       => 1
//	ResolveHosts(nil, length)                 => 0
func ResolveHosts(hosts []string, resolve func(string) int) int {
	if len(hosts) == 0 {
		return 0
	}

	counts := make(chan int)
	for _, item := range hosts {
		go func(item string) {
			counts <- resolve(item)
		}(item)
	}

	total := 0
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i <= len(hosts); i++ {
		total += <-counts
	}
	// CHANGE CODE ABOVE THIS LINE
	return total
}
