// Package jobfanin — Gopher Workplace challenge.
package jobfanin

import (
	"strings"
	"sync"
	"sync/atomic"
)

// RunJobs runs every job on its own goroutine and returns the total cost the
// jobs reported together with the number that were rejected as malformed. The
// function always returns: a rejected job must not strand the run.
//
// Examples:
//
//	RunJobs([]string{"a", "bb"}, cost) => 3, 0
//	RunJobs([]string{"", "ok"}, cost)  => 2, 1
//	RunJobs(nil, cost)                 => 0, 0
func RunJobs(jobs []string, cost func(string) int64) (int64, int) {
	if len(jobs) == 0 {
		return 0, 0
	}

	var total int64
	var rejected int64
	var wg sync.WaitGroup

	for _, job := range jobs {
		wg.Add(1)
		go func(job string) {
			// CHANGE CODE BELOW THIS LINE
			if strings.TrimSpace(job) == "" {
				atomic.AddInt64(&rejected, 1)
				return
			}
			atomic.AddInt64(&total, cost(job))
			wg.Done()
			// CHANGE CODE ABOVE THIS LINE
		}(job)
	}

	wg.Wait()
	return total, int(rejected)
}
