// Package notifyworker — Gopher Workplace challenge.
package notifyworker

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"
)

// Deliver pushes the notification to one channel: push, email, SMS.
type Deliver func(ctx context.Context, channel int) error

// WriteAudit records the delivery attempt in the audit log. It runs alongside
// the deliveries and, like them, must stop when the group is cancelled.
type WriteAudit func(ctx context.Context) error

// ErrNoChannels reports a notification with nowhere to go.
var ErrNoChannels = errors.New("no delivery channels configured")

// Notify delivers one notification over every configured channel while the
// audit record is written in parallel. All of it runs in one errgroup, so the
// first failure must stop every other worker — including the audit writer,
// which otherwise keeps a database transaction open on a delivery that already
// failed.
//
// Examples:
//
//	Notify(ctx, 3 channels, audit)          => nil
//	Notify(ctx, nil, audit)                 => ErrNoChannels
//	Notify(ctx, channel 0 failing, audit)   => errChannelDown (audit cancelled)
func Notify(ctx context.Context, channels []Deliver, audit WriteAudit) error {
	if len(channels) == 0 {
		return ErrNoChannels
	}
	g, gctx := errgroup.WithContext(ctx)

	for i, deliver := range channels {
		g.Go(func() error { return deliver(gctx, i) })
	}
	// CHANGE CODE BELOW THIS LINE
	g.Go(func() error { return audit(ctx) })
	// CHANGE CODE ABOVE THIS LINE

	return g.Wait()
}
