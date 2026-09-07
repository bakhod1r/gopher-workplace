// Package jobdispatch — Gopher Workplace challenge.
package jobdispatch

import "sync"

// DispatchJobs runs every render job through a pool of workers and streams the
// finished artefact names back on the returned channel. The consumer is meant
// to range over that channel, so it is closed once every job has been
// dispatched and every worker has finished. A workers value of zero or less
// means one worker.
//
// Examples:
//
//	jobs j1,j2 workers 2 render=upper => J1 J2 (any order), then closed
//	jobs j1    workers 5              => J1, then closed
//	jobs (none) workers 3             => closed immediately
func DispatchJobs(jobs []string, workers int, render func(job string) string) <-chan string {
	if workers < 1 {
		workers = 1
	}

	queue := make(chan string)
	results := make(chan string)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range queue {
				results <- render(job)
			}
		}()
	}

	go func() {
		for _, job := range jobs {
			queue <- job
		}
		close(queue)

		// CHANGE CODE BELOW THIS LINE
		wg.Wait()
		// CHANGE CODE ABOVE THIS LINE
	}()

	return results
}
