# Acknowledged, and Still in Memory

## Intuition

At-least-once delivery is a memory design as much as a protocol: the payload must live exactly as long as the possibility of a resend. An `Ack` that only *checks* membership keeps that possibility — and the payload — alive forever, so the pending map becomes an append-only log of everything the process ever published. Nothing looks unbounded in the code; the bound is simply never enforced.

## Approach

1. Delete the entry in `Ack`: the acknowledgement is what ends the payload's lifetime.
2. Keep the operation under the same lock as the rest of the pending-set access.
3. `delete` on a missing key is a no-op, so double acks stay harmless.
4. `Nack` still finds the payload, because a nacked message has not been acknowledged.

## Solution

```go
// Package pendingacks — Gopher Workplace challenge.
package pendingacks

import "sync"

// Publisher delivers messages at least once: every published message is held
// until the broker acknowledges it, so it can be resent. What is held is the
// whole payload, so the pending set — not the message rate — is the publisher's
// steady-state memory.
type Publisher struct {
	mu      sync.Mutex
	pending map[int][]byte
	sent    int
	resent  int
}

// NewPublisher builds an empty publisher.
//
// Examples:
//
//	Publish then Ack       => Pending() == 0
//	Publish then Nack      => the payload is resent, then Pending() == 0 after the Ack
//	100_000 published/acked => Pending() == 0 at the end
func NewPublisher() *Publisher {
	return &Publisher{pending: make(map[int][]byte)}
}

// Pending reports how many payloads are still held for retry.
func (p *Publisher) Pending() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.pending)
}

// Counts reports how many messages were sent and how many were resent.
func (p *Publisher) Counts() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.sent, p.resent
}

// Publish sends the payload and remembers it until it is acknowledged.
func (p *Publisher) Publish(id int, payload []byte, send func(id int, payload []byte)) {
	p.mu.Lock()
	p.pending[id] = payload
	p.sent++
	p.mu.Unlock()

	send(id, payload)
}

// Ack records the broker's acknowledgement of a message.
func (p *Publisher) Ack(id int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.pending, id)
}

// Nack resends the payload for a message the broker rejected.
func (p *Publisher) Nack(id int, send func(id int, payload []byte)) {
	p.mu.Lock()
	payload, ok := p.pending[id]
	if ok {
		p.resent++
	}
	p.mu.Unlock()

	if ok {
		send(id, payload)
	}
}
```

## Walkthrough

- `published_and_acked` publishes four messages and acknowledges all four.
- The defect looks each one up, confirms it is there and returns, so `Pending()` still reports 4 — the assertion fires immediately.
- The load test publishes 100,000 payloads of 128 bytes, acknowledging in batches of 64: the peak pending set must stay at 64, and with the defect it climbs to 100,000, some 12MB of payloads that can never be resent.
- `delete(p.pending, id)` bounds the set to what is genuinely in flight.

## Pitfalls

- The defect: `Ack` checks membership without deleting, so every payload ever published is retained. Fix: `delete(p.pending, id)`.
- Deleting on `Nack` instead, which drops the payload the retry needs.
- Assuming a Go map returns memory when it shrinks — it keeps its buckets, so the real fix is not to grow it unboundedly in the first place.
- Tracking only counts and not the payload lifetime; the count is small while the bytes are not.
