// Package presencefanout — Gopher Workplace challenge.
package presencefanout

import "sync"

// Hub broadcasts presence updates to the connected clients. Clients come and go
// constantly — a phone loses signal, a tab is closed — and each one runs a
// goroutine ranging over its channel until the hub says there is nothing more
// coming.
//
// Unsubscribing therefore has two halves: stop delivering to that client, and
// end its stream so the goroutine reading it can exit. A subscription that is
// removed but never ended is a goroutine and a socket held for the lifetime of
// the process.
type Hub struct {
	mu   sync.Mutex
	subs map[int]chan string
	next int
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{subs: make(map[int]chan string)}
}

// Subscribe registers a client and returns its id and stream.
func (h *Hub) Subscribe(buffer int) (int, <-chan string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	id := h.next
	h.next++
	ch := make(chan string, buffer)
	h.subs[id] = ch
	return id, ch
}

// Subscribers reports how many clients are connected.
func (h *Hub) Subscribers() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs)
}

// Publish delivers an update to every connected client, dropping it for a client
// whose buffer is full.
func (h *Hub) Publish(update string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, ch := range h.subs {
		select {
		case ch <- update:
		default:
		}
	}
}

// Unsubscribe disconnects a client: no further updates are delivered to it, and
// its stream ends so the goroutine reading it can exit. It is safe to call with
// an id that is already gone.
//
// Examples:
//
//	id, ch := h.Subscribe(4); h.Unsubscribe(id)  => the range over ch ends
func (h *Hub) Unsubscribe(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	delete(h.subs, id)
	// CHANGE CODE ABOVE THIS LINE
}
