// Package batchbuffer — Gopher Workplace challenge.
package batchbuffer

import "sync"

// scratch is the reusable formatting buffer that keeps the nightly run from
// allocating a byte slice per statement.
var scratch = make([]byte, 0, 64)

// RenderStatements formats one statement line per account, in account order.
// The formatting runs on workers goroutines because the batch is large and the
// formatting is the expensive part of the nightly run.
//
// Examples:
//
//	RenderStatements([]string{"a1"}, 1)     => ["statement:a1"]
//	RenderStatements(nil, 4)                => []
//	RenderStatements([]string{"a1"}, 0)     => []
func RenderStatements(accounts []string, workers int) []string {
	if len(accounts) == 0 || workers <= 0 {
		return nil
	}

	lines := make([]string, len(accounts))
	var wg sync.WaitGroup

	chunk := (len(accounts) + workers - 1) / workers
	for start := 0; start < len(accounts); start += chunk {
		end := start + chunk
		if end > len(accounts) {
			end = len(accounts)
		}

		wg.Add(1)
		go func(base int, part []string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			for i, account := range part {
				line := append(scratch[:0], "statement:"...)
				line = append(line, account...)
				lines[base+i] = string(line)
			}
			// CHANGE CODE ABOVE THIS LINE
		}(start, accounts[start:end])
	}

	wg.Wait()
	return lines
}
