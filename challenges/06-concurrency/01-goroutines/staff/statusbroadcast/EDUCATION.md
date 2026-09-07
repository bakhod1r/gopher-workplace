# Status Broadcast

## Intuition

Closing a channel is a statement: "no further value will ever be sent". A single poller cannot make that statement — it knows only about its own send. When each of them closes, the second `close` panics, and any send that arrives after the first `close` panics too. Both are fatal to the process; no `recover` in another goroutine can catch them.

The ownership rule that falls out of this is worth memorising: a channel is closed by the sender side, and when there are many senders, by one goroutine whose job is to wait for all of them.

## Approach

1. Senders send and `Done`, nothing else.
2. One extra goroutine calls `wg.Wait()` and then `close(updates)`.
3. That goroutine must not be the collector: the collector has to be receiving while the senders send, or an unbuffered channel deadlocks on the first send.

## Solution

```go
// Package statusbroadcast — Gopher Workplace challenge.
package statusbroadcast

import "sync"

// CollectStatuses polls every node on its own goroutine and returns the status
// lines they report, one per node, in whatever order they arrive. The channel
// is closed exactly once, by whoever knows that no sender is left.
//
// Examples:
//
//	CollectStatuses([]string{"a", "b"}, poll) => 2 status lines
//	CollectStatuses(nil, poll)                => []
//	CollectStatuses([]string{"a"}, poll)      => 1 status line
func CollectStatuses(nodes []string, poll func(string) string) []string {
	if len(nodes) == 0 {
		return nil
	}

	updates := make(chan string)
	var wg sync.WaitGroup
	wg.Add(len(nodes))

	for _, node := range nodes {
		go func(node string) {
			defer wg.Done()
			updates <- poll(node)
		}(node)
	}
	go func() {
		wg.Wait()
		close(updates)
	}()

	out := make([]string, 0, len(nodes))
	for update := range updates {
		out = append(out, update)
	}
	return out
}
```

## Walkthrough

- The `empty` and `single` cases pass with the bug in place — one sender, one close, no second sender to trip over it. This is exactly why the defect survives a unit test written against a one-node fixture.
- With two or more nodes the run dies with `close of closed channel` or `send on closed channel`, and the whole test binary goes down with it: a panic in a goroutine is not the caller's to catch.
- `TestCollectStatusesUnderLoad` polls 50,000 nodes and compares the collected set against the fleet, so a fix that drops or duplicates statuses is caught too.
- After the fix there is exactly one close, performed by a goroutine whose only job is to wait. The collector's `range` ends when the buffer is drained and the channel is closed, and every goroutine has returned by then.

## Pitfalls

- Calling `wg.Wait()` on the collecting goroutine before the `range`: with an unbuffered channel the senders block on their sends, the collector blocks in `Wait`, and the runtime reports `all goroutines are asleep - deadlock!`.
- Guarding the close with a `sync.Once` so it "only happens once". The close then happens after the *first* sender finishes, and the rest panic on send.
- Buffering the channel to `len(nodes)` and dropping the close entirely — the `range` never ends and the collector hangs forever.
- Counting receives instead of ranging, which works but silently changes the contract if a sender ever fails to send.
- Assuming a panic in a poller can be recovered by the caller. It cannot; each goroutine needs its own `recover` if that is the intent.
