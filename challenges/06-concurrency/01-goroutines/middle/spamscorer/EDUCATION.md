# Spam Scorer

## Intuition

Goroutines do not have parents in the runtime's eyes. A panic unwinds only the stack it started on, and when that stack is exhausted the runtime kills the program — the goroutine that launched it cannot catch anything. So a worker that runs untrusted code must carry its own safety net: a deferred `recover` registered before the call.

## Approach

1. `scores := make([]int, len(messages))`.
2. One goroutine per message, taking `i` and `msg` as parameters.
3. `defer wg.Done()` first — it must run last, after the recover.
4. `defer func() { if r := recover(); r != nil { scores[i] = -1 } }()` second.
5. Call `scores[i] = score(msg)`; on a panic the assignment never happens and the recovering defer fills in `-1`.
6. `wg.Wait()` and return.

## Solution

```go
// Package spamscorer — Gopher Workplace challenge.
package spamscorer

import "sync"

func ScoreMessages(messages []string, score func(message string) int) []int {
	scores := make([]int, len(messages))
	var wg sync.WaitGroup
	for i, msg := range messages {
		wg.Add(1)
		go func(i int, msg string) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					scores[i] = -1
				}
			}()
			scores[i] = score(msg)
		}(i, msg)
	}
	wg.Wait()
	return scores
}
```

## Walkthrough

- `all_scored` never enters the recover branch; the deferred closure runs, `recover()` returns nil, nothing is written.
- `one_panics` shows the containment: slot 1 becomes -1 while slots 0 and 2 keep their real scores, because each goroutine unwinds alone.
- `first_panics` proves position is irrelevant — there is no "first failure aborts" behaviour here.
- `every_message_panics` recovers twice, on two different stacks, and `wg.Wait()` still returns because `Done` was deferred first.
- `no_messages` allocates a zero-length slice and returns it directly.

## Pitfalls

- Wrapping the `go` statement in a `defer recover()` in the caller — it recovers nothing; the panicking goroutine has its own stack.
- Registering the recover defer before `wg.Done()`: the panic unwinds past `Done`, the runtime aborts, and no amount of `Wait` helps.
- Calling `recover()` outside a deferred function — it returns nil and the panic continues.
- Swallowing the panic without recording anything, which leaves the slot at 0 and silently marks a poisonous message as clean ham.
