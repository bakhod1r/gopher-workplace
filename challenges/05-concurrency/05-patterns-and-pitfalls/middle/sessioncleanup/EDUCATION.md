# Expired Session Sweep

## Intuition

Two pools chained by a channel is a pipeline whose stages are themselves concurrent. The reason to build it that way rather than "scan everything, then delete everything" is memory and latency: the intermediate list never has to exist in full, and the first delete happens milliseconds after the first scan.

The subtlety is termination. The middle channel has many writers — the whole scanner pool — so it cannot be closed by any one of them. The rule from fan-in applies again: a dedicated goroutine waits for the writers and closes.

## Approach

1. Guard the finished context; return an empty report when there are no shards. Floor both pool sizes at 1.
2. Derive a cancellable context, `defer cancel()`.
3. Feeder goroutine sends shard names on `shardCh` (cancel-aware) and closes it.
4. Scanner pool: range `shardCh`, call `scan`, send each session ID on `sessionCh`.
5. Closer goroutine: `scanPool.Wait(); close(sessionCh)`.
6. Deleter pool: range `sessionCh`, call `del`, and append the ID to `deleted` under a mutex, bumping `scanned`.
7. `delPool.Wait()`; return the first error or the sorted report.

## Solution

```go
func SweepSessions(ctx context.Context, shards []string, scanners, deleters int, scan func(context.Context, string) ([]string, error), del func(context.Context, string) error) (CleanupReport, error) {
	if err := ctx.Err(); err != nil {
		return CleanupReport{}, err
	}
	if len(shards) == 0 {
		return CleanupReport{Deleted: []string{}}, nil
	}
	if scanners < 1 {
		scanners = 1
	}
	if deleters < 1 {
		deleters = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var mu sync.Mutex
	var firstErr error
	deleted := []string{}
	scanned := 0

	fail := func(err error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = err
			cancel()
		}
		mu.Unlock()
	}

	shardCh := make(chan string)
	go func() {
		defer close(shardCh)
		for _, shard := range shards {
			select {
			case shardCh <- shard:
			case <-runCtx.Done():
				return
			}
		}
	}()

	sessionCh := make(chan string)

	var scanPool sync.WaitGroup
	for w := 0; w < scanners; w++ {
		scanPool.Add(1)
		go func() {
			defer scanPool.Done()
			for shard := range shardCh {
				if runCtx.Err() != nil {
					continue
				}
				sessions, err := scan(runCtx, shard)
				if err != nil {
					fail(err)
					continue
				}
				for _, s := range sessions {
					select {
					case sessionCh <- s:
					case <-runCtx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		scanPool.Wait()
		close(sessionCh)
	}()

	var delPool sync.WaitGroup
	for w := 0; w < deleters; w++ {
		delPool.Add(1)
		go func() {
			defer delPool.Done()
			for session := range sessionCh {
				if runCtx.Err() != nil {
					continue
				}
				if err := del(runCtx, session); err != nil {
					fail(err)
					continue
				}
				mu.Lock()
				scanned++
				deleted = append(deleted, session)
				mu.Unlock()
			}
		}()
	}
	delPool.Wait()

	mu.Lock()
	err := firstErr
	mu.Unlock()
	if err != nil {
		return CleanupReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return CleanupReport{}, err
	}

	sort.Strings(deleted)
	return CleanupReport{Scanned: scanned, Deleted: deleted}, nil
}
```

## Walkthrough

Four hundred shards, five scanners, nine deleters: the scanner pool produces 800 session IDs and the deleter pool consumes them as they appear. The unbuffered middle channel provides the back-pressure — if deletion falls behind, scanners block on their send rather than piling 800 IDs into memory.

Shutdown runs down the chain: the feeder closes `shardCh`, the scanners drain and return, `scanPool.Wait()` unblocks and closes `sessionCh`, the deleters drain and return, and `delPool.Wait()` returns to the caller. Waiting on the deleter pool alone is sufficient because it transitively depends on every earlier stage having finished.

## Pitfalls

- `close(sessionCh)` inside a scanner: the other four scanners panic on their next send.
- Closing `sessionCh` right after starting the scanner pool: the deleters see an empty channel and the sweep deletes nothing.
- A scanner sending with a bare `sessionCh <- s` after cancellation: the deleters have stopped reading and the scanner leaks.
- Returning a partial report with the error: the operator believes the sweep completed and does not re-run it.
