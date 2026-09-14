// Package oncebootstrap — Gopher Workplace challenge.
package oncebootstrap

import "sync"

// Client is the lazily built handle to the config service.
type Client struct {
	Endpoint string
}

// Bootstrapper builds the client on first use. The config service is often not
// reachable yet when the first request arrives — it is starting in parallel
// during a deploy — so a failed bootstrap must be *retried* by the next caller.
// A success, on the other hand, is final: the client is shared and dialled once.
type Bootstrapper struct {
	mu     sync.Mutex
	once   sync.Once
	client *Client
	err    error
}

// Get returns the shared client, dialling on first use. It returns the dial
// error if the bootstrap failed; the next call tries again.
//
// Examples:
//
//	b.Get(failing); b.Get(working)  => error, then a client — two dials
//	b.Get(working); b.Get(working)  => same client twice — one dial
func (b *Bootstrapper) Get(dial func() (*Client, error)) (*Client, error) {
	// CHANGE CODE BELOW THIS LINE
	b.once.Do(func() {
		b.client, b.err = dial()
	})
	return b.client, b.err
	// CHANGE CODE ABOVE THIS LINE
}
