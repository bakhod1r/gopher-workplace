// Package sessionmapwrite — Gopher Workplace challenge.
package sessionmapwrite

import "sync"

// BuildIndex resolves every session token to its account on a pool of workers
// and returns the token-to-account index.
//
// The index map is shared by all of the workers.
//
// Examples:
//
//	BuildIndex(["t1" "t2"], 2, resolve) => {"t1":"acct:t1" "t2":"acct:t2"}
//	BuildIndex(["t1"], 4, resolve)      => {"t1":"acct:t1"}
//	BuildIndex(nil, 2, resolve)         => {}
func BuildIndex(tokens []string, workers int, resolve func(token string) string) map[string]string {
	index := make(map[string]string, len(tokens))
	if len(tokens) == 0 {
		return index
	}
	if workers < 1 {
		workers = 1
	}

	var mu sync.Mutex
	resolved := 0

	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, tok := range tokens {
			jobs <- tok
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for tok := range jobs {
				account := resolve(tok)

				// CHANGE CODE BELOW THIS LINE
				index[tok] = account
				// CHANGE CODE ABOVE THIS LINE

				mu.Lock()
				resolved++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	_ = resolved
	return index
}
