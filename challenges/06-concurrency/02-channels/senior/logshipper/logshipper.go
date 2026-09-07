// Package logshipper — Gopher Workplace challenge.
package logshipper

// ShipTail consumes a build log stream produced by the build agent and returns
// the last keep lines, which is what the UI shows when a build fails. The
// stream is owned by the agent: the shipper only reads from it. A keep of zero
// or less returns nothing.
//
// Examples:
//
//	lines a,b,c keep 2 => [b c]
//	lines a     keep 5 => [a]
//	lines a,b   keep 0 => nil
func ShipTail(lines chan string, keep int) []string {
	if keep < 1 {
		for range lines {
		}
		return nil
	}

	tail := make([]string, 0, keep)
	for line := range lines {
		if len(tail) == keep {
			tail = tail[1:]
		}
		tail = append(tail, line)
	}

	// CHANGE CODE BELOW THIS LINE
	close(lines)
	// CHANGE CODE ABOVE THIS LINE

	return tail
}
