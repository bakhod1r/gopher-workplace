# Render Job Dispatcher

## Intuition

Closing `queue` retires the workers. Closing `results` retires the *consumer*. They are two separate statements to two separate audiences, and the code only makes the first one.

## Approach

1. Follow each channel to its consumer: `queue` is ranged by the workers, `results` by the caller.
2. `close(queue)` ends the workers' loops, which lets `wg.Wait()` return.
3. At that moment no further send on `results` is possible — so that is where `close(results)` belongs.

## Solution

```go
	go func() {
		for _, job := range jobs {
			queue <- job
		}
		close(queue)

		// CHANGE CODE BELOW THIS LINE
		wg.Wait()
		close(results)
		// CHANGE CODE ABOVE THIS LINE
	}()
```

## Walkthrough

Two jobs, two workers. Both results are received by the caller, the queue closes, both workers exit, and `wg.Wait()` returns — and then the dispatcher goroutine simply ends. The caller's `range` is still parked on a channel that no longer has a sender and will never be closed, so it waits forever. Adding `close(results)` after the wait turns that into a clean end of stream; with no jobs at all, the wait returns immediately and the caller sees a closed channel straight away.

## Pitfalls

- `defer close(results)` in a worker: it fires while other workers are still sending, and they panic.
- Closing `results` right after `close(queue)`, before the wait — the still-running workers panic on their next send.
- Calling `wg.Wait()` on the caller's goroutine instead: the workers block sending into `results` that nobody is draining yet.
- "Fixing" it in the consumer with a counted loop instead of `range`; that only moves the knowledge of when the stream ends to the wrong side.
