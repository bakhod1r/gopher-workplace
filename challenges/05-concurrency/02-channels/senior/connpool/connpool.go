// Package connpool — Gopher Workplace challenge.
package connpool

import "sync"

// RunQueries executes every query against the database, holding at most limit
// connections open at any moment — the pool is what stops a report from
// exhausting the database's connection budget. Results come back in query
// order. A limit of zero or less means one connection.
//
// Examples:
//
//	queries q1,q2,q3 limit 2 run=upper => [Q1 Q2 Q3], never 3 connections at once
//	queries q1       limit 4           => [Q1]
//	queries (none)   limit 2           => nil
func RunQueries(queries []string, limit int, run func(query string) string) []string {
	if len(queries) == 0 {
		return nil
	}
	if limit < 1 {
		limit = 1
	}

	// CHANGE CODE BELOW THIS LINE
	connections := make(chan struct{}, len(queries))
	// CHANGE CODE ABOVE THIS LINE

	rows := make([]string, len(queries))

	var wg sync.WaitGroup
	for i, query := range queries {
		connections <- struct{}{}
		wg.Add(1)

		go func(i int, query string) {
			defer wg.Done()
			defer func() { <-connections }()
			rows[i] = run(query)
		}(i, query)
	}
	wg.Wait()

	return rows
}
