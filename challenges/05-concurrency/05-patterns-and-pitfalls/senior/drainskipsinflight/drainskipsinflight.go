// Package drainskipsinflight — Gopher Workplace challenge.
package drainskipsinflight

import "sync"

// DrainReport accounts for every job the drain saw: the ones the workers
// finished, and the ones the feeder never handed out.
type DrainReport struct {
	Done    []string
	Skipped []string
}

// DrainQueue works through the queue with a pool of workers and stops
// gracefully when shutdown is closed: the feeder stops handing out new jobs,
// and every job already taken by a worker is finished.
//
// Every job must end up in exactly one of the two report slices — an operator
// re-queues Skipped after the deploy, so a job that appears in neither is lost
// work.
//
// Examples:
//
//	DrainQueue(open shutdown, ["a" "b"], 2, handle)   => {["ok:a" "ok:b"] []}
//	DrainQueue(closed shutdown, ["a"], 2, handle)     => {[] ["a"]}
//	DrainQueue(open shutdown, nil, 2, handle)         => {[] []}
func DrainQueue(shutdown <-chan struct{}, jobs []string, workers int, handle func(string) string) DrainReport {
	done := []string{}
	skipped := []string{}
	if len(jobs) == 0 {
		return DrainReport{Done: done, Skipped: skipped}
	}
	if workers < 1 {
		workers = 1
	}

	// The queue is filled up front: everything in it has been handed out.
	queue := make(chan string, len(jobs))

	var mu sync.Mutex
	for _, job := range jobs {
		select {
		case <-shutdown:
			skipped = append(skipped, job)
		default:
			queue <- job
		}
	}
	close(queue)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range queue {
				// CHANGE CODE BELOW THIS LINE
				select {
				case <-shutdown:
					continue
				default:
				}
				// CHANGE CODE ABOVE THIS LINE

				out := handle(job)
				mu.Lock()
				done = append(done, out)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	sortStrings(done)
	sortStrings(skipped)
	return DrainReport{Done: done, Skipped: skipped}
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
