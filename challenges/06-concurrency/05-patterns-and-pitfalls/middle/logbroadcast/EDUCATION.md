# Log Tail Broadcast

## Intuition

Beginners reach for one channel and several readers, and are surprised that each value goes to exactly one of them. Channels distribute; they do not duplicate. Broadcast has to be built: N channels, N goroutines, and a publisher that writes the same value N times.

The second decision is buffering. Unbuffered, the publisher is pinned to the slowest subscriber. Buffered per subscriber, a slow archive writer falls behind in its own queue while the live viewer stays current — which is exactly what a log tail wants.

## Approach

1. Return an empty map when there are no subscribers.
2. Create `feeds[sub] = make(chan string, len(lines))` for each subscriber, and pre-create `out[sub] = []string{}` so the map is never grown concurrently.
3. Consumer goroutine per subscriber: `for line := range feeds[sub]`, appending `write(sub, line)` into a local slice; publish that slice into `out[sub]` under a mutex when the channel closes.
4. Publisher goroutine: for each line, send it to every feed, `select`ing on `done`; when the stream ends (or `done` fires) close every feed.
5. Wait for the publisher and every consumer, then return the map.

## Solution

```go
func BroadcastLog(done <-chan struct{}, lines []string, subscribers []string, write func(subscriber, line string) string) map[string][]string {
	out := make(map[string][]string, len(subscribers))
	if len(subscribers) == 0 {
		return out
	}

	feeds := make(map[string]chan string, len(subscribers))
	for _, sub := range subscribers {
		feeds[sub] = make(chan string, len(lines))
		out[sub] = []string{}
	}

	var mu sync.Mutex
	var consumers sync.WaitGroup
	for _, sub := range subscribers {
		consumers.Add(1)
		go func(sub string, feed <-chan string) {
			defer consumers.Done()
			written := []string{}
			for line := range feed {
				written = append(written, write(sub, line))
			}
			mu.Lock()
			out[sub] = written
			mu.Unlock()
		}(sub, feeds[sub])
	}

	var publisher sync.WaitGroup
	publisher.Add(1)
	go func() {
		defer publisher.Done()
		defer func() {
			for _, feed := range feeds {
				close(feed)
			}
		}()
		for _, line := range lines {
			for _, sub := range subscribers {
				select {
				case <-done:
					return
				case feeds[sub] <- line:
				}
			}
		}
	}()

	publisher.Wait()
	consumers.Wait()

	return out
}
```

## Walkthrough

Four hundred lines and seven subscribers means 2 800 sends, all from one publisher goroutine, each feed sized to hold the whole stream. Every subscriber's consumer sees the lines in the order the publisher sent them, so each of the seven result slices is the full stream in order — the property the test checks line by line.

The publisher owns all seven channels and is the only goroutine that closes them, in a `defer` so an early `done` return closes them too. That is what lets the seven consumers finish their `range` loops and publish their slices, and why `consumers.Wait()` always returns.

## Pitfalls

- One shared channel for all subscribers: each line reaches exactly one of them, and the archive silently misses most of the log.
- Unbuffered feeds: the publisher blocks on the slowest subscriber, so one wedged consumer stops the whole tail — head-of-line blocking.
- Closing the feeds from the consumers: the publisher panics sending on a closed channel.
- Writing `out[sub]` from the consumers *while* the publisher may still be growing the map: pre-creating every key first is what makes the concurrent writes safe under one mutex.
