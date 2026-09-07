// Package webhookfanout — Gopher Workplace challenge.
package webhookfanout

import "sync"

// FanoutWebhooks hands every item to deliver on its own goroutine and returns one
// error slot per item, in input order. A single misbehaving item must not take
// the process down: a panic inside deliver is reported as that item's error.
//
// Examples:
//
//	FanoutWebhooks([]string{"a", "b"}, ok)      => [<nil> <nil>]
//	FanoutWebhooks([]string{"bad"}, f)          => [errFailed]
//	FanoutWebhooks([]string{"boom"}, panicking) => [error containing "panicked"]
func FanoutWebhooks(hooks []string, deliver func(string) error) []error {
	errs := make([]error, len(hooks))
	var wg sync.WaitGroup

	for i, item := range hooks {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			errs[i] = deliver(item)
			// CHANGE CODE ABOVE THIS LINE
		}(i, item)
	}

	wg.Wait()
	return errs
}
