# Trace Flush

## Intuition

Fan-in has one canonical shape:

```go
go func() {
	wg.Wait()
	close(out)
}()
```

Both halves matter. `wg.Wait()` off the caller's goroutine is what lets `Flush` return a live stream instead of blocking until the work is done. `close(out)` is the *only* thing that ends the consumer's `for range`.

The planted defect keeps the first half and drops the second. Nothing errors: every span is delivered, every flusher exits cleanly, and the collector then waits forever for a close that will never come — visible in production as export buffers that grow and traces that never ship.

The close must not move into the flushers either: several producers closing one channel is a `close of closed channel` panic, and a producer closing while another still sends is a `send on closed channel` panic. Exactly one closer, after all senders are done.

## Approach

1. Keep the closer goroutine — it is the piece that decouples `Flush` from the work.
2. Close the channel there, immediately after `wg.Wait()` returns.
3. Leave the flushers as pure senders.

## Solution

```go
go func() {
	wg.Wait()
	close(out)
}()
```

## Walkthrough

- `drain` consumes with `for range` on a side goroutine under a timeout, so a missing close is reported as a failure instead of hanging the suite — the failure mode is a hang, and a test suite must never reproduce it faithfully.
- `shards=0` is the sharpest small case: no span is ever sent, so the *only* thing the test can observe is the close.
- `shards=1, perShard=0` catches a "fix" that closes after the first send.
- The 500 × 1_000 test proves the close happens *after* the last flusher: an early close would panic on the next send, and short shard counts would show up as missing spans.
- The goroutine settle confirms the closer itself exits rather than parking forever on `wg.Wait()`.

## Pitfalls

- Closing inside each flusher — panics as soon as there are two shards.
- `defer close(out)` in `Flush` itself: it fires when `Flush` returns, long before the flushers are done.
- Calling `wg.Wait()` in `Flush` before returning the channel: it deadlocks, since nobody is receiving yet on an unbuffered channel.
- Having the consumer close the channel: the senders are still running and will panic.
