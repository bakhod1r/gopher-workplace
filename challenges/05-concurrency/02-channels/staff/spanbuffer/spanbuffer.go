// Package spanbuffer — Gopher Workplace challenge.
package spanbuffer

import "sync"

// Span is one trace span waiting to be exported.
type Span struct {
	TraceID string
	Millis  int64
}

// Export pumps every span from in to export, running at most window exports
// concurrently. The window is what protects the collector: it is sized from the
// downstream connection limit, and exceeding it drops spans on the floor at the
// far end. Export returns once every span has been exported.
//
// Examples:
//
//	Export(in, sink, 4) => every span reaches sink, at most 4 at a time
//	Export(in, sink, 0) => window collapses to 1
func Export(in <-chan Span, export func(Span), window int) {
	if window < 1 {
		window = 1
	}
	slots := make(chan struct{}, window)
	var wg sync.WaitGroup

	for s := range in {
		slots <- struct{}{}
		wg.Add(1)
		// CHANGE CODE BELOW THIS LINE
		go func(s Span) {
			defer wg.Done()
			<-slots
			export(s)
		}(s)
		// CHANGE CODE ABOVE THIS LINE
	}
	wg.Wait()
}
