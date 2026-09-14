# Shard Count Collector

## Intuition

A merged channel has exactly one legitimate closer, and the whole point of the `wg.Wait()` goroutine is to be it. The forwarders each closing "their" results channel is a category error: the channel is not theirs, it is shared.

## Approach

1. Identify every `close(results)` in the code — there are two.
2. The one after `wg.Wait()` is correct: it runs once, after every forwarder is done.
3. The one at the end of each forwarder runs N times and races the real one; delete it.

## Solution

```go
func CollectShards(shards []<-chan int) []int {
	results := make(chan int)

	var wg sync.WaitGroup
	for _, shard := range shards {
		wg.Add(1)
		go func(shard <-chan int) {
			defer wg.Done()
			for count := range shard {
				results <- count
			}
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
		}(shard)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var counts []int
	for c := range results {
		counts = append(counts, c)
	}
	sort.Ints(counts)

	return counts
}
```

## Walkthrough

Two shards, two forwarders. Shard A drains first and closes `results`; the caller's `range` ends early, so counts from shard B are lost — and moments later forwarder B closes the already-closed channel and the process panics with "close of closed channel". Removing the forwarder close leaves exactly one closer: `wg.Wait()` returns only after both forwarders finished sending, so nothing is lost and nothing is closed twice.

## Pitfalls

- Guarding with `sync.Once` or a `closed bool`: it stops the panic and still ends the stream before the other shards have sent.
- Using `defer close(results)` in the forwarder — same bug, better hidden.
- Dropping the closer goroutine and calling `wg.Wait()` before the drain loop: every forwarder blocks on its send and nothing terminates.
- Buffering `results` to paper over the early close; the counts are still cut short.
