// Package sessionwatch — Gopher Workplace challenge.
package sessionwatch

import "context"

// Revalidate asks the identity provider whether the session is still valid.
type Revalidate func(ctx context.Context) error

// WatchSession revalidates a logged-in session on every tick until either the
// provider rejects it, the ticks stop, or the session context ends. The
// returned channel carries the reason the watcher stopped and is closed when
// the goroutine is gone: a watcher that survives its own cancelled context
// keeps a session — and its credentials — alive after logout.
//
// Examples:
//
//	WatchSession(ctx, ticks, ok provider); close(ticks) => channel closes, no error
//	WatchSession(ctx, ticks, provider rejecting)        => errSessionRevoked
//	WatchSession(ctx, ticks, ok provider); cancel(ctx)  => context.Canceled
func WatchSession(ctx context.Context, ticks <-chan struct{}, check Revalidate) <-chan error {
	stopped := make(chan error, 1)

	go func() {
		defer close(stopped)
		for {
			// CHANGE CODE BELOW THIS LINE
			if _, open := <-ticks; !open {
				return
			}
			if err := check(ctx); err != nil {
				stopped <- err
				return
			}
			// CHANGE CODE ABOVE THIS LINE
		}
	}()

	return stopped
}
