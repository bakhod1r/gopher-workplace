# Chat Presence Sweeper

## Intuition

Time-based batching is the same loop as count-based batching with the "batch is full" test replaced by a channel arm. Everything interesting is in the flush rule: flush on a tick, flush on close, and never flush nothing.

## Approach

1. Keep `snapshots [][]string` and a `pending []string` window.
2. Write a `publish` closure: no-op when empty, otherwise append `pending` and reset it to `nil`.
3. `select` on `joins` (comma-ok) and `ticks`.
4. Close → publish and return. Tick → publish. Join → append.

## Solution

```go
func SweepPresence(joins <-chan string, ticks <-chan time.Time) [][]string {
	var (
		snapshots [][]string
		pending   []string
	)

	publish := func() {
		if len(pending) == 0 {
			return
		}
		snapshots = append(snapshots, pending)
		pending = nil
	}

	for {
		select {
		case user, ok := <-joins:
			if !ok {
				publish()
				return snapshots
			}
			pending = append(pending, user)
		case <-ticks:
			publish()
		}
	}
}
```

## Walkthrough

`a` and `b` join, so `pending` is `[a b]`. The tick fires: the window is published and `pending` becomes nil, which means the next `append` allocates a fresh array rather than overwriting the frame already handed to the caller. A second tick with nothing pending returns immediately, so no empty frame is emitted. `c` joins, `joins` closes, and the final publish carries `[c]`.

## Pitfalls

- `pending = pending[:0]` instead of `pending = nil`: the published snapshot and the next window share one array, and the frame you already sent mutates.
- Publishing on every tick unconditionally, which spams clients with empty presence frames.
- Forgetting the flush on close and dropping everyone who joined after the last tick.
- Assuming a nil `ticks` needs a special code path — a nil channel already disables the arm.
