# DNS Resolver Race

## Intuition

In a race the *losers* are the interesting part. Cancelling `runCtx` releases the ones parked inside `lookup` watching the context — the `slow-*` resolvers — but it does nothing for a resolver that already got its answer and is now blocked on `answers <- answer`. That goroutine is waiting for a receiver, not for a context, and the single `<-answers` in the broken version provides exactly one.

With 32 fast resolvers, 31 of them leak on every query. In production that is 31 sockets per lookup.

## Approach

1. Range `answers` instead of taking one value: every late sender gets received and can exit.
2. Keep the first answer and ignore the rest — the winner is whoever arrived first.
3. The loop ends when the closer goroutine closes `answers`, which happens only after `wg.Wait()`, i.e. after every resolver goroutine has returned.
4. Decide the return value afterwards: an answer if one was seen, otherwise `ctx.Err()` or `ErrAllResolversFailed`.

## Solution

```go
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

	answer := ""
	found := false
	for a := range answers {
		if !found {
			answer, found = a, true
			cancel()
		}
	}

	if !found {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return "", ErrAllResolversFailed
	}
	return answer, nil
}
```

## Walkthrough

- `winner_after_failures`, `single_resolver` and `all_failed` pass in both versions: at most one resolver ever sends, so there is nothing left to abandon.
- `TestFirstAnswerLeavesNoResolverBehind` uses 32 resolvers that all succeed. The broken version receives one answer and returns; the other 31 stay blocked on their send, and no amount of `cancel()` helps them. The bounded goroutine check reports the leak instead of letting the test hang.
- With the drain, the first arrival wins and cancels, the remaining 31 hand over their answers to a loop that throws them away, `wg.Wait()` completes, `answers` closes, and the loop ends.
- `query_abandoned`: the guard at the top returns before any goroutine is started, so there is nothing to clean up.

## Pitfalls

- Buffering `answers` to `len(resolvers)` instead of draining: it removes the leak, but the closer goroutine still has to run, and the pattern breaks the moment a resolver can send twice.
- Returning inside the range loop as soon as the first answer arrives: exactly the original bug, moved one line.
- Dropping the `cancel()` in the loop and relying on the deferred one: the slow resolvers then stay in `lookup` until the drain finishes, which it cannot do until they return.
- Calling `wg.Wait()` on the caller's goroutine before receiving: nobody is reading `answers`, so the first successful resolver blocks and the whole query deadlocks.
