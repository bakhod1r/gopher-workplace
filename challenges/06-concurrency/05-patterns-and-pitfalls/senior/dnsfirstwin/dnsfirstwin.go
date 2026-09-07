// Package dnsfirstwin — Gopher Workplace challenge.
package dnsfirstwin

import (
	"context"
	"errors"
	"sync"
)

// ErrAllResolversFailed reports that no resolver answered the query.
var ErrAllResolversFailed = errors.New("all resolvers failed")

// FirstAnswer asks every configured resolver at once and returns the first
// answer that comes back. The losing lookups are cancelled through the shared
// context, and the function does not return until every one of them has
// finished — a resolver goroutine that outlives the query holds a socket.
//
// Examples:
//
//	FirstAnswer(live ctx, "svc", ["dead-a" "ok-b"], lookup) => "ok-b:1.2.3.4"
//	FirstAnswer(live ctx, "svc", ["dead-a"], lookup)        => ErrAllResolversFailed
//	FirstAnswer(cancelled ctx, "svc", ["ok-a"], lookup)     => context.Canceled
func FirstAnswer(ctx context.Context, name string, resolvers []string, lookup func(context.Context, string, string) (string, error)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(resolvers) == 0 {
		return "", ErrAllResolversFailed
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	answers := make(chan string)

	var wg sync.WaitGroup
	for _, resolver := range resolvers {
		wg.Add(1)
		go func(resolver string) {
			defer wg.Done()
			answer, err := lookup(runCtx, resolver, name)
			if err != nil {
				return
			}
			answers <- answer
			cancel()
		}(resolver)
	}

	go func() {
		wg.Wait()
		close(answers)
	}()

	// CHANGE CODE BELOW THIS LINE
	answer, ok := <-answers
	if !ok {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return "", ErrAllResolversFailed
	}
	return answer, nil
	// CHANGE CODE ABOVE THIS LINE
}
