// Package orderedmap — Gopher Workplace challenge.
package orderedmap

import "sync"

// Stream renders every page concurrently and emits the rendered pages on the
// returned channel **in page order**, closing it when the document is complete.
//
// The consumer writes the pages straight into a PDF as they arrive, so it cannot
// reorder them: page 7 arriving before page 3 is a document with its pages
// shuffled. Rendering is slow and independent, which is why it is done
// concurrently — the ordering constraint is on the output, not the work.
//
// Examples:
//
//	Stream(pages, 4, render)  => rendered pages 0, 1, 2, … in order
func Stream(pages []int, workers int, render func(page int) string) <-chan string {
	out := make(chan string)

	// CHANGE CODE BELOW THIS LINE
	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for _, page := range pages {
			jobs <- page
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for page := range jobs {
				out <- render(page)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	// CHANGE CODE ABOVE THIS LINE

	return out
}
