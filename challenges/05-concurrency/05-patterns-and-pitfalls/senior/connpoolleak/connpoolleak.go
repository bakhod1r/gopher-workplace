// Package connpoolleak — Gopher Workplace challenge.
package connpoolleak

import "sync"

// RunQueries executes every query using a fixed pool of database connections
// and returns the rows in query order together with the number of queries the
// database rejected.
//
// The pool is a buffered channel of connection IDs: taking a connection is a
// receive, returning it is a send. A connection that is never returned is gone
// for the life of the process.
//
// Examples:
//
//	RunQueries(["a" "b"], 2, exec)     => ["rows:a" "rows:b"], 0
//	RunQueries(["bad-a"], 2, exec)     => [""], 1
//	RunQueries(nil, 2, exec)           => [], 0
func RunQueries(queries []string, size int, exec func(conn int, query string) (string, error)) ([]string, int) {
	if len(queries) == 0 {
		return []string{}, 0
	}
	if size < 1 {
		size = 1
	}

	pool := make(chan int, size)
	for i := 0; i < size; i++ {
		pool <- i
	}

	out := make([]string, len(queries))

	var mu sync.Mutex
	failures := 0

	var wg sync.WaitGroup
	for i, query := range queries {
		wg.Add(1)
		go func(i int, query string) {
			defer wg.Done()

			conn := <-pool
			// CHANGE CODE BELOW THIS LINE
			rows, err := exec(conn, query)
			if err != nil {
				mu.Lock()
				failures++
				mu.Unlock()
				return
			}
			out[i] = rows
			pool <- conn
			// CHANGE CODE ABOVE THIS LINE
		}(i, query)
	}
	wg.Wait()

	return out, failures
}
