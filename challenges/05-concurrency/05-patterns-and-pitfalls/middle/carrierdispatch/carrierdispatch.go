// Package carrierdispatch — Gopher Workplace challenge.
package carrierdispatch

import "context"

// Message is one SMS waiting for its carrier gateway.
type Message struct {
	Carrier string
	Body    string
}

// DispatchByCarrier partitions the outbox by carrier and gives each carrier a
// single dispatcher goroutine. Carriers therefore run in parallel, while the
// messages of one carrier keep their outbox order — a two-part SMS delivered
// out of order arrives as gibberish, and most gateways serialise per
// connection anyway.
//
// The result maps each carrier to its receipts, in outbox order. The first
// send error cancels the other carriers and is returned with a nil map.
//
// Examples:
//
//	DispatchByCarrier(live ctx, [{att a} {tmo b} {att c}], send) => {att:[att/a att/c] tmo:[tmo/b]}
//	DispatchByCarrier(live ctx, [{att bad-x}], send)             => errSend
//	DispatchByCarrier(cancelled ctx, [{att a}], send)            => context.Canceled
func DispatchByCarrier(ctx context.Context, outbox []Message, send func(context.Context, Message) (string, error)) (map[string][]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
