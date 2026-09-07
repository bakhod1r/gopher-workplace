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
	// CHANGE CODE BELOW THIS LINE
	if _, ok := p.pending[id]; !ok {
		return
	}
	// CHANGE CODE ABOVE THIS LINE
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
