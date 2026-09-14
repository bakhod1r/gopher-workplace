# Social Timeline Fan-In

## Intuition

Merging N channels into one is trivial — every producer just sends into the same channel. The interesting question is who closes it. No producer knows whether it is the last one, and closing twice panics, so the answer is always the same: a dedicated goroutine that waits on the WaitGroup and then closes.

## Approach

1. Start `out` as an empty non-nil slice; return early when there are no feeds.
2. Create `merged := make(chan string)` and a `sync.WaitGroup`.
3. For each source: `wg.Add(1)` on the caller's goroutine, then launch a producer that sends each `render(source, post)` with a `select` against `done`.
4. Closer goroutine: `wg.Wait()` then `close(merged)`.
5. Collect on the caller's goroutine with `for v := range merged`, then `sort.Strings(out)`.

## Solution

```go
func MergeFeeds(done <-chan struct{}, feeds map[string][]string, render func(source, post string) string) []string {
	out := []string{}
	if len(feeds) == 0 {
		return out
	}

	merged := make(chan string)

	var wg sync.WaitGroup
	for source, posts := range feeds {
		wg.Add(1)
		go func(source string, posts []string) {
			defer wg.Done()
			for _, post := range posts {
				select {
				case <-done:
					return
				case merged <- render(source, post):
				}
			}
		}(source, posts)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	for v := range merged {
		out = append(out, v)
	}

	sort.Strings(out)
	return out
}
```

## Walkthrough

Twelve sources with sixty posts each produce 720 values on one unbuffered channel. Each producer blocks on its send until the collector takes the value, so the merge is naturally back-pressured — no unbounded buffering, and a fast source cannot run ahead of the consumer. When a producer runs out of posts it returns and calls `wg.Done`; when the twelfth does, the closer's `wg.Wait()` unblocks, `merged` closes, and the collector's `range` ends.

With `done` already closed, every producer's `select` takes the `done` arm on its first post, the closer closes an empty channel, and the collector returns `[]string{}` — a clean, instantaneous teardown.

## Pitfalls

- `close(merged)` inside a producer: the other producers panic with "send on closed channel".
- `wg.Add(1)` inside the producer goroutine: the closer can run `wg.Wait()` before any `Add` lands and close the channel while producers are still sending.
- Collecting after `wg.Wait()` on the caller's goroutine: nobody is reading, every producer blocks on its first send, and the program deadlocks.
- Comparing the merged slice without sorting: the test passes on one run and fails on the next.
