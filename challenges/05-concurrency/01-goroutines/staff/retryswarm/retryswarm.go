// Package retryswarm — Gopher Workplace challenge.
package retryswarm

import "sync"

// Attempt performs one try of a task against the flaky upstream. It reports nil
// once the task has succeeded; anything else is a failure worth retrying.
type Attempt func(task, attempt int) error

// Run drives every task concurrently, retrying a failing task until it succeeds
// or until maxAttempts tries have been made, and returns one result per task in
// task order: nil if the task eventually succeeded, otherwise the error from
// its last attempt.
//
// The upstream is not idempotent, so a task must never have two attempts in
// flight at once, and no attempt may be made after the task has succeeded. The
// parallelism across *different* tasks is the whole point of the swarm.
//
// Examples:
//
//	Run([]int{0, 1}, 3, alwaysOK)          => [nil nil], one attempt each
//	Run([]int{0}, 3, failsOnceThenWorks)   => [nil], two attempts
func Run(tasks []int, maxAttempts int, do Attempt) []error {
	out := make([]error, len(tasks))

	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			errs := make([]error, maxAttempts)

			var inner sync.WaitGroup
			for n := 0; n < maxAttempts; n++ {
				inner.Add(1)
				go func() {
					defer inner.Done()
					errs[n] = do(task, n)
				}()
			}
			inner.Wait()

			out[i] = errs[maxAttempts-1]
			for _, err := range errs {
				if err == nil {
					out[i] = nil
					break
				}
			}
			// CHANGE CODE ABOVE THIS LINE
		}()
	}
	wg.Wait()

	return out
}
