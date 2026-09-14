// Package pageorder — Gopher Workplace challenge.
package pageorder

import "sync"

// Page is one rendered page of a paginated report.
type Page struct {
	Index int
	Body  string
}

// Render renders every page concurrently across a fixed pool of workers and
// emits them to out in *input order*. The consumer streams the pages straight
// into a PDF, so page 7 must arrive after page 6 — rendering may happen in any
// order, but delivery may not.
//
// Examples:
//
//	Render(pages, render, out, 4) => pages 0,1,2,… in order, then out closes
//	Render(nil, render, out, 4)   => out is closed with nothing sent
func Render(pages []string, render func(string) Page, out chan<- Page, workers int) {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan int)
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				p := render(pages[i])
				p.Index = i
				out <- p
			}
		}()
	}

	for i := range pages {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	// CHANGE CODE ABOVE THIS LINE

	close(out)
}
