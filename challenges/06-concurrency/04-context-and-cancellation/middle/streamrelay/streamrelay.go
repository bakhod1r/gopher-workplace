// Package streamrelay — Gopher Workplace challenge.
package streamrelay

import (
	"context"
)

// PushEvent writes one server-sent event to the subscriber's connection and
// flushes it.
type PushEvent func(ctx context.Context, event string) error

// RelayEvents pumps a live event feed to one SSE subscriber until either the
// feed closes or the subscriber goes away. The loop must never block on the
// feed alone: an idle feed with a disconnected subscriber would pin a goroutine
// and a connection for as long as the process lives, which is how an SSE
// endpoint quietly runs a server out of file descriptors.
//
// It returns how many events were delivered and why the relay stopped: nil when
// the feed closed, ctx.Err() when the subscriber went away, or the writer's own
// error.
//
// Examples:
//
//	RelayEvents(ctx, closed empty feed, push)         => 0, nil
//	RelayEvents(ctx, feed of 3 events then closed, push) => 3, nil
//	RelayEvents(cancelled ctx, feed, push)            => 0, context.Canceled
func RelayEvents(ctx context.Context, feed <-chan string, push PushEvent) (int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
