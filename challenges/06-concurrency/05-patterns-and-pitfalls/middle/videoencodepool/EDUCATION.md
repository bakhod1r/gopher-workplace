# Transcode Farm Worker Pool

## Intuition

Two independent choices make this pool: *how many goroutines* (fixed, because encoding saturates a core) and *what a failure means* (data, not control flow). Once errors are values inside the result struct, the concurrency code has no error path at all — every worker takes a job, fills a slot, and moves on.

## Approach

1. Return `[]EncodeOutcome{}` for an empty queue; floor `workers` at 1.
2. Allocate `out` with `len(clips)` — one slot per clip, each with a single writer.
3. Feeder goroutine: send `0..len(clips)-1` on `jobs`, then `close(jobs)`.
4. `workers` goroutines: `for i := range jobs`, call `encode(clips[i])`, and write `out[i]` with either the profile or the error.
5. `wg.Wait()` and return `out`.

## Solution

```go
func EncodeClips(clips []string, workers int, encode func(clip string) (string, error)) []EncodeOutcome {
	out := make([]EncodeOutcome, len(clips))
	if len(clips) == 0 {
		return []EncodeOutcome{}
	}
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range clips {
			jobs <- i
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				profile, err := encode(clips[i])
				if err != nil {
					out[i] = EncodeOutcome{Clip: clips[i], Err: err}
					continue
				}
				out[i] = EncodeOutcome{Clip: clips[i], Profile: profile}
			}
		}()
	}
	wg.Wait()

	return out
}
```

## Walkthrough

The unbuffered `jobs` channel is the load balancer: six encoders each take the next index as soon as they are free, so a slow 4K clip does not hold up the five short ones behind it — exactly what a per-worker pre-sliced queue would get wrong.

Because worker A only ever writes `out[i]` for the index it pulled, and no two workers pull the same index, the writes are disjoint. The `wg.Wait()` is the happens-before edge that makes all of them visible to the caller, so the report is race-free without a single lock.

Every seventh clip is corrupt in the large test, and the outcome slice still has 500 entries in queue order with `errEncode` in exactly the right 72 of them.

## Pitfalls

- Splitting the queue into `len(clips)/workers` fixed chunks: one chunk of long clips leaves the other encoders idle.
- Returning early on the first error: 499 clips that would have encoded fine are thrown away.
- Appending outcomes to a shared slice: a data race, and the order no longer matches the queue.
- Forgetting `close(jobs)`: every worker blocks on an empty channel forever and `wg.Wait()` deadlocks.
