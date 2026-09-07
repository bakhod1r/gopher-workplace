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
			// CHANGE CODE BELOW THIS LINE
			receipts <- mail
			// CHANGE CODE ABOVE THIS LINE
		}
	}()

	return receipts, done
}
