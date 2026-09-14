# Closing the broker

## Intuition

Every panic this puzzle can produce comes from the same question: who is allowed
to close a channel, and how many times? The broker created every subscriber
channel, so the broker closes them — once, at `Close`. The `closed` flag is not
bookkeeping for the caller's benefit; it is the guard that makes "send on closed"
and "close of closed" unreachable.

The late subscriber is the interesting case. It must receive *something* that ends
a range loop, and a fresh closed channel does exactly that — as long as it is
never stored, because stored means closed again by the next `Close`.

## Approach

1. `Subscribe`: if `b.closed`, make a channel, close it, return it — no map write.
   Otherwise `make(chan string, SubBuffer)`, append to `b.subs[topic]`, return it.
2. `Publish`: if `b.closed`, return `0, ErrClosed`. Otherwise send to each channel
   in `b.subs[topic]`, counting sends. A missing topic ranges over a nil slice and
   returns `0, nil` for free.
3. `Close`: return early if already closed; otherwise set `closed = true` and close
   every channel in every topic.

## Solution

```go
func (b *Broker) Subscribe(topic string) <-chan string {
	if b.closed {
		ch := make(chan string)
		close(ch)
		return ch
	}
	ch := make(chan string, SubBuffer)
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}

func (b *Broker) Publish(topic, msg string) (int, error) {
	if b.closed {
		return 0, ErrClosed
	}
	n := 0
	for _, ch := range b.subs[topic] {
		ch <- msg
		n++
	}
	return n, nil
}

func (b *Broker) Close() {
	if b.closed {
		return
	}
	b.closed = true
	for _, chans := range b.subs {
		for _, ch := range chans {
			close(ch)
		}
	}
}
```

## Walkthrough

`Publish("orders","a")` then `Publish("orders","b")` leaves two values in the
subscriber's buffer. `Close` closes the channel, which does not discard them: the
receiver drains `a`, then `b`, and only the third receive reports `ok == false`,
ending the range loop. That is why "close" is a *send-side* statement.

After `Close`, `Publish` returns before touching any channel — the only reason
sending to a closed subscriber never happens. And `Subscribe("orders")` on the
closed broker returns a channel that is closed but absent from `subs`, so the
second `Close` iterates the same set as the first and closes nothing twice.

`Publish` to an unknown topic reads a missing map key, gets the nil slice, ranges
zero times, and returns `0, nil` — no special case needed.

## Pitfalls

- Storing the late subscriber's closed channel in `subs`: the next `Close` closes
  it again and panics.
- Setting `closed = true` *after* closing the channels: correct here, but it stops
  being correct the moment anything concurrent is added. Flip the flag first.
- Draining subscriber buffers in `Close` "to be tidy" — the buffered messages are
  the subscriber's, and the test asserts they survive.
- Returning `errors.New("broker is closed")` instead of `ErrClosed`; `errors.Is`
  fails on a look-alike.
- Making `Close` a no-op when there are no subscribers but forgetting to set
  `closed`, so `Publish` keeps succeeding.
- Using an unbuffered channel in `Subscribe`: the first `Publish` with no active
  receiver deadlocks.
- Counting subscribers instead of successful sends in `Publish` — the same number
  today, but the counter should describe what happened.
