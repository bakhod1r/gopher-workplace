// Package queuenoclose — Gopher Workplace challenge.
package queuenoclose

import "sync"

// ProcessQueue works through the job queue with a pool of workers and returns
// each job's receipt in queue order.
//
// Examples:
//
//	ProcessQueue(["a" "b"], 2, handle) => ["ok:a" "ok:b"]
//	ProcessQueue(["a"], 4, handle)     => ["ok:a"]
//	ProcessQueue(nil, 2, handle)       => []
func ProcessQueue(jobs []string, workers int, handle func(string) string) []string {
	if len(jobs) == 0 {
		return []string{}
	}
	if workers < 1 {
		workers = 1
	}

	out := make([]string, len(jobs))
	queue := make(chan int)

	// CHANGE CODE BELOW THIS LINE
	go func() {
		for i := range jobs {
			queue <- i
		}
	}()
	// CHANGE CODE ABOVE THIS LINE

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range queue {
				out[i] = handle(jobs[i])
			}
		}()
	}
	wg.Wait()

	return out
}
