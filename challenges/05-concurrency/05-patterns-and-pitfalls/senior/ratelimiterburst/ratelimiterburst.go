// Package ratelimiterburst — Gopher Workplace challenge.
package ratelimiterburst

import "sync"

// CallUpstream issues every outbound request through the gateway's concurrency
// limiter and returns the responses in request order.
//
// The upstream contract allows limit concurrent connections and drops anything
// above it, so the limiter is load-bearing: a request must wait for a free slot
// rather than proceeding without one.
//
// Examples:
//
//	CallUpstream(["a" "b"], 1, call) => ["resp:a" "resp:b"]
//	CallUpstream(["a"], 4, call)     => ["resp:a"]
//	CallUpstream(nil, 2, call)       => []
func CallUpstream(requests []string, limit int, call func(string) string) []string {
	if len(requests) == 0 {
		return []string{}
	}
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)
	out := make([]string, len(requests))

	var wg sync.WaitGroup
	for i, req := range requests {
		wg.Add(1)
		go func(i int, req string) {
			defer wg.Done()

			// CHANGE CODE BELOW THIS LINE
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			default:
			}
			// CHANGE CODE ABOVE THIS LINE

			out[i] = call(req)
		}(i, req)
	}
	wg.Wait()

	return out
}
