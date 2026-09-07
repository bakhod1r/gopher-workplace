# Dead-Letter Drain On Shutdown

## Intuition

The outer loop waits for work; the inner loop is supposed to *stop* waiting. The only thing that distinguishes them is a `default` arm — and without it the inner `select` is just another blocking receive, so the shutdown path hangs precisely when the queue has been fully drained.

## Approach

1. Read the inner `select`: one case, no `default`.
2. On an open, empty queue that case is never ready.
3. Add a `default` arm that returns what has been drained.

## Solution

```go
		case <-stop:
			for {
				select {
				case message, ok := <-queue:
					if !ok {
						return drained
					}
					drained = append(drained, message)
				// CHANGE CODE BELOW THIS LINE
				default:
					return drained
					// CHANGE CODE ABOVE THIS LINE
				}
			}
		}
```

## Walkthrough

Stop is closed with `m1,m2,m3` buffered. The drain reaches the stop arm, the inner loop pulls all three messages, and then the queue is empty but still open — the producer never closed it, because the producer is being shut down too. The buggy inner `select` parks there for ever and the pod never exits. With `default`, that same iteration returns the three messages immediately: nothing lost, and a clean shutdown.

## Pitfalls

- Returning straight from the `stop` arm without the inner loop: fast, and every buffered dead letter is dropped.
- Adding a short `time.After` arm instead of `default`: it terminates, but it adds latency to every shutdown and can still cut a fast producer short.
- Checking `len(queue) == 0` and breaking — a check-then-act race with any producer still running.
- Dropping the comma-ok in the inner receive, which turns a closed queue into an endless stream of empty messages.
