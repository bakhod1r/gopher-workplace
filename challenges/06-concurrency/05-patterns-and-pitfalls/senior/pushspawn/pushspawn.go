// Package pushspawn — Gopher Workplace challenge.
package pushspawn

import "sync"

// FanOutPush sends one notification to every device token with at most limit
// pushes in flight, using a buffered channel as a counting semaphore, and
// reports how many tokens accepted it.
//
// The device list is the whole install base — millions of tokens — so the
// limit has to bound live goroutines, not merely live gateway calls.
//
// Examples:
//
//	FanOutPush(["a" "b"], 1, push) => 2
//	FanOutPush(["gone-a"], 2, push) => 0
//	FanOutPush(nil, 2, push)        => 0
func FanOutPush(tokens []string, limit int, push func(token string) error) int {
	if len(tokens) == 0 {
		return 0
	}
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)

	var mu sync.Mutex
	delivered := 0

	var wg sync.WaitGroup
	for _, token := range tokens {
		wg.Add(1)
		// CHANGE CODE BELOW THIS LINE
		go func(token string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if err := push(token); err != nil {
				return
			}
			mu.Lock()
			delivered++
			mu.Unlock()
		}(token)
		// CHANGE CODE ABOVE THIS LINE
	}
	wg.Wait()

	return delivered
}
