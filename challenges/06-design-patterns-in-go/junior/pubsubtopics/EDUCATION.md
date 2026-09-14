# Topic Broker

## Intuition

A broker is a map from a name to a list of listeners. Publishing is a loop over
that list; subscribing is appending to it. Everything interesting about pub/sub
comes from what the loop does when a listener is slow — but at this level the
buffer absorbs that, and the shape of the pattern is the lesson: the publisher
holds no reference to any subscriber, only to a topic string.

The one subtlety is channel direction. The broker must keep a bidirectional
`chan string` so it can send; the caller only ever receives, so it gets the
`<-chan string` view. Go converts the first into the second implicitly on return.

## Approach

1. `NewBroker` allocates the map — a nil map panics on the first write.
2. `Subscribe` makes a channel with `SubBuffer` capacity, appends it to
   `b.subs[topic]`, and returns it.
3. `Publish` looks up the topic, sends to each channel, and counts the sends.
   A missing key yields a nil slice, so the loop runs zero times and returns 0.

## Solution

```go
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]chan string)}
}

func (b *Broker) Subscribe(topic string) <-chan string {
	ch := make(chan string, SubBuffer)
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}

func (b *Broker) Publish(topic, msg string) int {
	n := 0
	for _, ch := range b.subs[topic] {
		ch <- msg
		n++
	}
	return n
}
```

## Walkthrough

`b.Subscribe("orders")` twice puts two channels in `b.subs["orders"]`.
`b.Publish("orders", "hello")` ranges over both and sends `"hello"` to each, so
each subscriber sees the message once — a fan-out, not a queue where the first
reader wins.

`b.Publish("shipping", "x")` indexes a key that was never written. Reading a
missing key from a map returns the zero value, here a nil slice; ranging over
nil is legal and does nothing, so the count is 0 and there is no special case
to write.

`TestSubscriberChannelIsBuffered` publishes `SubBuffer` times with nobody
receiving. Each send lands in the buffer and returns immediately. The
`SubBuffer + 1`-th send would block — which is exactly the problem the later
pub/sub puzzles have to solve.

## Pitfalls

- Declaring `subs` but never allocating it: the first `Subscribe` panics with
  "assignment to entry in nil map".
- Returning the same channel to every subscriber of a topic, which turns fan-out
  into a work queue where one subscriber steals another's message.
- Making the channel unbuffered: `Publish` then blocks until someone receives,
  and the single-goroutine tests deadlock.
- Storing `[]<-chan string` in the map — the broker can no longer send on them.
- Special-casing the unknown topic with `if _, ok := b.subs[topic]; !ok`, when
  ranging the nil slice already does the right thing.
- Counting subscribers with `len(b.subs[topic])` before the loop instead of
  counting actual deliveries; they agree here, but they stop agreeing the moment
  delivery can fail.
