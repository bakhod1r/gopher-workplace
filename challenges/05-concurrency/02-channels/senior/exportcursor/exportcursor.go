// Package exportcursor — Gopher Workplace challenge.
package exportcursor

// ExportPages fetches every cursor page of a data export concurrently, using
// at most workers fetchers, and returns the page bodies in cursor order.
// A workers value of zero or less means one.
//
// Examples:
//
//	cursors c1,c2,c3 workers 2 fetch=upper => [C1 C2 C3]
//	cursors c1       workers 4             => [C1]
//	cursors (none)   workers 2             => nil
func ExportPages(cursors []string, workers int, fetch func(cursor string) string) []string {
	if len(cursors) == 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(cursors) {
		workers = len(cursors)
	}

	type page struct {
		index int
		body  string
	}

	queue := make(chan int)
	pages := make(chan page, len(cursors))

	for w := 0; w < workers; w++ {
		go func() {
			for i := range queue {
				pages <- page{index: i, body: fetch(cursors[i])}
			}
		}()
	}

	go func() {
		for i := range cursors {
			queue <- i
		}
		close(queue)
	}()

	bodies := make([]string, len(cursors))
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i < workers; i++ {
		// CHANGE CODE ABOVE THIS LINE
		p := <-pages
		bodies[p.index] = p.body
	}

	return bodies
}
