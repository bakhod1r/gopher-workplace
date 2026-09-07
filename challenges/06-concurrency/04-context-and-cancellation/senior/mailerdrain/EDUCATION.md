# Blocked on a Receipt Nobody Wants

## Intuition

Cancellation reaches a goroutine only where the goroutine can hear it, and a bare channel send hears nothing. Once the reader stops receiving, the send parks forever: the deferred `close` never runs, the goroutine never exits, and everything it holds stays reachable — the classic Go leak, hiding in a line that looks like plain bookkeeping.

## Approach

1. Turn the receipt publication into a `select` with two cases.
2. One case sends on `receipts`, the other waits on `ctx.Done()`.
3. The `ctx.Done()` case returns, letting `defer close(receipts)` run.
4. The delivery loop is otherwise unchanged.

## Solution

```go
// Package mailerdrain — Gopher Workplace challenge.
package mailerdrain

import "context"

// SendMail hands one message to the SMTP client.
type SendMail func(ctx context.Context, mail string) error

// DrainMailbox delivers the outbox in the background and publishes a receipt
// for every message that went out. The receipt channel is unbuffered — the
// reader sets the pace — and the second channel is closed when the drain
// goroutine exits, so a caller that stops reading can still see it finish.
//
// Examples:
//
//	DrainMailbox(ctx, 3 mails, ok client)      => 3 receipts, then both channels close
//	DrainMailbox(ctx, 3 mails, client failing) => 0 receipts, then both channels close
//	cancel the context and stop reading        => done closes anyway
func DrainMailbox(ctx context.Context, mails []string, send SendMail) (<-chan string, <-chan struct{}) {
	receipts := make(chan string)
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer close(receipts)

		for _, mail := range mails {
			if err := send(ctx, mail); err != nil {
				return
			}
			select {
			case receipts <- mail:
			case <-ctx.Done():
				return
			}
		}
	}()

	return receipts, done
}
```

## Walkthrough

- `reader_leaves_after_one` reads one receipt, then cancels and stops reading.
- The goroutine delivers the next message and reaches the send. With the defect it parks there permanently, so `done` is never closed.
- The test's bounded wait runs out and reports the leaked goroutine instead of hanging.
- With the `select`, the cancelled context wins the send, the goroutine returns, and the deferred `close(done)` tells the test it is gone.

## Pitfalls

- The defect: a bare `receipts <- mail` send blocks forever once the reader leaves. Fix: `select` on the send and `ctx.Done()`.
- Buffering the channel "to be safe" — it only postpones the block until the buffer fills.
- Checking `ctx.Err()` before the send: the reader can leave while the send is parked.
- Dropping `defer close(receipts)`, which leaves `range` over the channel hanging even when the goroutine exits.
