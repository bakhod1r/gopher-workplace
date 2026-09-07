// Package compactionmerge — Gopher Workplace challenge.
package compactionmerge

// MergeSegments rewrites every segment of an LSM level through the compactor
// and returns the merged segment names in order. The compactor runs on its own
// goroutine and streams its output over an unbuffered channel, so a slow
// consumer applies backpressure instead of letting the merge buffer the level
// in memory.
//
// Examples:
//
//	segments s1,s2 compact=upper => [S1 S2]
//	segments s1    compact=upper => [S1]
//	segments (none)              => nil
func MergeSegments(segments []string, compact func(segment string) string) []string {
	merged := make(chan string)
	finished := make(chan struct{})

	go func() {
		defer close(finished)
		for _, segment := range segments {
			merged <- compact(segment)
		}
		close(merged)
	}()

	// CHANGE CODE BELOW THIS LINE
	<-finished
	// CHANGE CODE ABOVE THIS LINE

	var out []string
	for name := range merged {
		out = append(out, name)
	}

	return out
}
