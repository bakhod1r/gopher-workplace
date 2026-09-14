# Database Connection Pool

## Intuition

A pool is a loan. Every borrow needs exactly one return, on every path out of the function — and Go has one construct that guarantees that: `defer`, registered immediately after the borrow succeeds.

The broken version returns the connection as the last statement of the success path, so a failing query keeps it. With four connections and sixty-seven failures, the pool is empty long before the run finishes and every remaining query blocks forever on `<-pool`. There is no error and no panic; the service simply stops answering.

## Approach

1. Immediately after `conn := <-pool`, register `defer func() { pool <- conn }()`.
2. Delete the manual `pool <- conn` at the end of the success path — with the `defer` in place it would return the connection twice and eventually block on a full pool.
3. Leave the failure accounting and the ordered write alone.

## Solution

```go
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
			defer func() { pool <- conn }()

			rows, err := exec(conn, query)
			if err != nil {
				mu.Lock()
				failures++
				mu.Unlock()
				return
			}
			out[i] = rows
		}(i, query)
	}
	wg.Wait()

	return out, failures
}
```

## Walkthrough

- `one_rejected` passes in the broken version: one failure leaks one of the two connections, and the remaining query runs on the survivor. A single-failure test cannot see this.
- `TestRunQueriesSurvivesRepeatedFailures` runs 200 queries, 67 of them failing, through a pool of 4. The fourth failure empties the pool and every later goroutine parks on `<-pool` forever; `wg.Wait()` never returns and the bounded helper reports the starvation instead of hanging the suite.
- With the `defer`, a failing query gives its connection straight back, so the pool size is invariant and the run completes with the right rows and the right failure count.
- Note the ordering inside the goroutine: `defer wg.Done()` is registered first and therefore runs *last*, after the connection has been returned — exactly what you want if a future version ever waits on pool capacity.

## Pitfalls

- Keeping the manual `pool <- conn` as well as the `defer`: the connection is returned twice, the buffered channel eventually fills, and the return blocks.
- Returning the connection before `exec`: the pool no longer limits anything, and two goroutines use the same connection at once.
- Recovering from a panic in `exec` but returning the connection only in the non-panicking path: `defer` covers both; nothing else does.
- Sizing the pool larger to "fix" the hang: it delays the starvation instead of preventing it.
