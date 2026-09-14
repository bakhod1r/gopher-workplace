# Multipart Upload Resume

## Intuition

Closing a channel is a producer's announcement that nothing more will be sent. A consumer has no standing to make that announcement — it cannot know what the producer intends to do next, and here the producer is very much still sending.

## Approach

1. Note who created the channel and who closes it: the uploader, on both counts.
2. The resumer only needs to stop reading, which the `break` already does.
3. Delete the `close(progress)`.

## Solution

```go
	for part := range progress {
		stored = append(stored, part)
		if part == upTo {
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
			break
		}
	}
```

## Walkthrough

The uploader is streaming `p1..p4` and the resumer stops at `p2`. In the buggy version the resumer closes the channel and breaks; the uploader's next send — `p3` — panics with "send on closed channel", on a goroutine that has done nothing wrong. Even when the uploader has already finished and closed, the resumer's close panics with "close of closed channel". Removing it leaves the resumer as a pure reader: it takes what it needs, breaks, and the uploader finishes and closes on its own schedule.

## Pitfalls

- Draining the rest of the stream after the break "to be polite": harmless, but it makes the resumer wait for an upload it no longer cares about.
- Signalling the uploader to stop by closing: cancellation needs a *separate* channel that the consumer owns.
- Changing the parameter to `<-chan string` — the right instinct, and it changes a signature the task fixes.
- Recovering from the panic inside the uploader, which leaves the progress stream in a state nobody can reason about.
