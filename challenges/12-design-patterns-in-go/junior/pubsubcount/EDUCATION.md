# Counting Subscribers

## Intuition

The routing table is a `map[string][]chan string`, so every question ops asks is
a question about that map. The trap is that in Go a map read and a map write
look almost identical, and only one of them may happen here: `CountSubscribers`
must not leave a topic behind just because someone asked about it.

Go makes the safe version the easy one. Indexing an absent key returns the zero
value — a nil slice — without inserting anything, and `len` of a nil slice is 0.
So the naive expression is already correct.

## Approach

1. `Subscribe` makes the buffered channel and appends it under the topic — the
   only mutation in the file.
2. `CountSubscribers` returns `len(b.subs[topic])`.
3. `TotalSubscribers` ranges the map summing those lengths.
4. `Topics` collects the keys with a non-empty subscriber list and sorts them,
   because map iteration order is deliberately random.

## Solution

```go
func (b *Broker) Subscribe(topic string) <-chan string {
	ch := make(chan string, SubBuffer)
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}

func (b *Broker) CountSubscribers(topic string) int {
	return len(b.subs[topic])
}

func (b *Broker) TotalSubscribers() int {
	total := 0
	for _, chans := range b.subs {
		total += len(chans)
	}
	return total
}

func (b *Broker) Topics() []string {
	topics := make([]string, 0, len(b.subs))
	for topic, chans := range b.subs {
		if len(chans) > 0 {
			topics = append(topics, topic)
		}
	}
	slices.Sort(topics)
	return topics
}
```

`Topics` with `maps` and `slices` imported and no empty-topic filter is a
one-liner: `return slices.Sorted(maps.Keys(b.subs))`.

## Walkthrough

Subscribing twice to `"orders"` appends two channels to one slice, so
`CountSubscribers("orders")` is 2 while `len(b.subs)` — the number of *topics* —
is 1. `TotalSubscribers` deliberately counts the former across all topics: three
subscriptions spread over two topics is 3.

`TestCountUnknownTopic` then checks the read-only property: after asking about
`"nobody-here"`, `Topics()` is still empty. Had `CountSubscribers` been written
as `b.subs[topic] = append(b.subs[topic])` or gone through a "get-or-create"
helper, the topic would now exist with zero subscribers and the listing would
leak it.

`TestTopicsSorted` subscribes to `"audit"` twice; the output has one `"audit"`,
because the topics are map keys and a key exists once no matter how many
subscribers hang off it.

## Pitfalls

- Writing a `getOrCreate(topic)` helper and calling it from the read paths, which
  makes every query grow the map.
- Returning map keys unsorted: the test passes locally and fails in CI, because
  Go randomises map iteration order on every run.
- Confusing `len(b.subs)` (topics) with the sum of the slice lengths
  (subscriptions) in `TotalSubscribers`.
- Returning `nil` from `Topics` and then indexing it in a caller — safe here
  since `len(nil)` is 0, but an allocated empty slice is friendlier.
- Sorting the map keys into a package-level scratch slice reused between calls,
  so two callers stomp on each other's result.
- Making the channel unbuffered, which makes `Publish` block on the first send.
