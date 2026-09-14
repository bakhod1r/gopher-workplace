# Build Artifact Mirror Race

## Intuition

A race and a bounded pool pull in opposite directions. A pool wants to block the *spawner* until a slot is free; a race wants every candidate ready to abandon its place in the queue the instant somebody wins. That is why the semaphore acquire moves inside the goroutine and becomes a `select` against `ctx.Done()`.

## Approach

1. Guard the finished context; an empty mirror list is `ErrAllMirrorsFailed`. Floor `limit` at 1.
2. Derive a cancellable context, `defer cancel()`.
3. `sem` with capacity `limit`; `results` buffered to `len(mirrors)` so no send can block.
4. One goroutine per mirror: `select` to acquire the slot or bail on `Done`; `defer` the release; re-check `runCtx.Err()`; call `fetch`; on success send the copy and `cancel()`.
5. `wg.Wait()`, `close(results)`, then receive: a value means a winner, a closed empty channel means everybody failed.

## Solution

```go
func FetchArtifact(ctx context.Context, artifact string, mirrors []string, limit int, fetch func(context.Context, string, string) (int, error)) (ArtifactCopy, error) {
	if err := ctx.Err(); err != nil {
		return ArtifactCopy{}, err
	}
	if len(mirrors) == 0 {
		return ArtifactCopy{}, ErrAllMirrorsFailed
	}
	if limit < 1 {
		limit = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, limit)
	results := make(chan ArtifactCopy, len(mirrors))

	var wg sync.WaitGroup
	for _, mirror := range mirrors {
		wg.Add(1)
		go func(mirror string) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
			case <-runCtx.Done():
				return
			}
			defer func() { <-sem }()

			if runCtx.Err() != nil {
				return
			}
			n, err := fetch(runCtx, mirror, artifact)
			if err != nil {
				return
			}
			results <- ArtifactCopy{Mirror: mirror, Bytes: n}
			cancel()
		}(mirror)
	}

	wg.Wait()
	close(results)

	copyOf, ok := <-results
	if !ok {
		if err := ctx.Err(); err != nil {
			return ArtifactCopy{}, err
		}
		return ArtifactCopy{}, ErrAllMirrorsFailed
	}
	return copyOf, nil
}
```

## Walkthrough

`["slow-1" "slow-2" "slow-3" "ok-fast" "slow-4"]` with `limit` 5 starts all five. `ok-fast` returns bytes, publishes its copy, and calls `cancel()`. Each slow mirror is parked on `<-ctx.Done()` inside `fetch`, so all four unblock immediately and return an error that is simply dropped. `wg.Wait()` returns, `results` closes, and the caller reads the one buffered winner.

With 120 dead mirrors and `limit` 4, nobody ever wins: only four `fetch` calls can be in flight because the other goroutines are blocked on `sem <- struct{}{}`, and when the last one fails the closed empty channel yields `ErrAllMirrorsFailed`.

## Pitfalls

- Acquiring the slot before `go`: the caller's loop blocks on mirrors that will never be needed, and the race stalls behind slow losers.
- An unbuffered `results` channel with only one reader: a second mirror that also succeeds blocks on its send forever, and `wg.Wait()` never returns.
- Returning as soon as a winner is received, without `wg.Wait()`: the losing goroutines outlive the call, which the race detector and any leak check will flag.
- Treating a loser's `context.Canceled` as the outcome: the caller sees a cancellation error even though a mirror actually won.
