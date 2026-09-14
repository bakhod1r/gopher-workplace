# Backpressure, spelled out

## Intuition

A channel send has exactly two modes: block, or `select`-with-`default`. Every
overflow policy in existence is built from those two plus a decision about what to
do when the `default` branch fires.

- `Block` — plain `s.C <- msg`.
- `DropNewest` — try the send; on `default`, count and move on.
- `DropOldest` — try the send; on `default`, do a non-blocking *receive* to free a
  slot, count the eviction, and try once more.

The retry after eviction is a single attempt, not a loop: this broker is the only
sender, so freeing one slot is enough. With a zero-size buffer there is nothing to
receive, the second attempt fails too, and `DropOldest` degrades to `DropNewest` —
the behaviour falls out of the code rather than needing a special case.

## Approach

1. `Subscribe`: clamp `buffer` at 0, `make(chan string, buffer)`, build the `Sub`,
   append it to `b.subs[topic]`, return it.
2. `Publish`: range `b.subs[topic]`, switch on `s.policy`, update `st.Delivered`,
   `st.Dropped` and `s.dropped` per the rules, return `st`.
3. `Backlog`: `len(s.C)`.

## Solution

```go
func (b *Broker) Subscribe(topic string, buffer int, p Policy) *Sub {
	if buffer < 0 {
		buffer = 0
	}
	s := &Sub{C: make(chan string, buffer), policy: p}
	b.subs[topic] = append(b.subs[topic], s)
	return s
}

func (b *Broker) Publish(topic, msg string) Stats {
	var st Stats
	for _, s := range b.subs[topic] {
		switch s.policy {
		case Block:
			s.C <- msg
			st.Delivered++
		case DropOldest:
			select {
			case s.C <- msg:
				st.Delivered++
			default:
				select {
				case <-s.C: // evict the oldest
				default:
				}
				s.dropped++
				st.Dropped++
				select {
				case s.C <- msg:
					st.Delivered++
				default:
				}
			}
		default: // DropNewest
			select {
			case s.C <- msg:
				st.Delivered++
			default:
				s.dropped++
				st.Dropped++
			}
		}
	}
	return st
}

func (s *Sub) Backlog() int { return len(s.C) }
```

## Walkthrough

Buffer 2, three publishes. Under `DropNewest` the buffer holds `1, 2`; the third
send finds no room, so `3` never exists as far as the subscriber is concerned and
the drain yields `[1 2]`. Under `DropOldest` the third publish receives `1` off the
front — discarding it — then sends `3`, leaving `2, 3`. Same three messages, same
buffer, opposite survivors: that is the choice the subscriber is making.

The `Stats` asymmetry is deliberate. `DropNewest` reports `{0, 1}` because nothing
was delivered; `DropOldest` reports `{1, 1}` because something was delivered *and*
something was lost. A single counter could not express both.

`TestBlockWaitsForRoom` shows the cost of the third policy: the second `Publish`
is parked inside the send until the subscriber receives. Nothing is dropped, and
the publisher now runs at the subscriber's speed.

## Pitfalls

- Looping `for len(s.C) > 0 { <-s.C }` in `DropOldest`: that empties the queue
  instead of evicting one message.
- A blocking `<-s.C` for the eviction, which deadlocks on a zero-size buffer with
  no receiver.
- Retrying the send in a `for` loop after eviction: with another sender in play it
  spins, and here it buys nothing.
- Counting a `DropOldest` publish as delivered only, so the loss is invisible.
- Keeping one broker-wide `dropped` counter, which cannot tell you *which*
  subscriber is falling behind — the one thing the number is for.
- Using `cap(s.C)` for `Backlog`: that is the buffer size, constant forever.
- Applying `Block` inside a loop over subscribers while holding a lock — one slow
  subscriber then blocks every other topic too. (This broker takes no lock at all,
  so concurrent publishers are out of scope — but the trap is worth knowing before
  you add one.)
