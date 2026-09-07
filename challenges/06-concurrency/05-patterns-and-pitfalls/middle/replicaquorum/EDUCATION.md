# Replicated Write Quorum

## Intuition

A quorum write is a race with a threshold. The mechanics are the same as a first-success race — cancellable context, buffered result channel, closer goroutine — but the trigger moves: instead of cancelling on the first send, the collector cancels when the count reaches `quorum`. Everything after that point is best-effort and its result is simply discarded.

## Approach

1. Guard the finished context. If `len(replicas) == 0` or `quorum > len(replicas)`, quorum is unreachable — return `ErrQuorumNotReached`. Floor `quorum` at 1.
2. Derive a cancellable context, `defer cancel()`.
3. One goroutine per replica; a successful `write` sends the replica name on the buffered `acks` channel.
4. Closer goroutine: `wg.Wait(); close(acks)`.
5. Collector on the caller's goroutine: range `acks`, appending until `quorum` names are held, then `cancel()` — but keep ranging so the channel drains and the closer finishes.
6. Sort and return, or report `ErrQuorumNotReached`.

## Solution

```go
func WriteQuorum(ctx context.Context, record string, replicas []string, quorum int, write func(context.Context, string, string) error) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if quorum < 1 {
		quorum = 1
	}
	if len(replicas) == 0 || quorum > len(replicas) {
		return nil, ErrQuorumNotReached
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	acks := make(chan string, len(replicas))

	var wg sync.WaitGroup
	for _, replica := range replicas {
		wg.Add(1)
		go func(replica string) {
			defer wg.Done()
			if err := write(runCtx, replica, record); err != nil {
				return
			}
			acks <- replica
		}(replica)
	}

	go func() {
		wg.Wait()
		close(acks)
	}()

	got := make([]string, 0, quorum)
	for replica := range acks {
		if len(got) < quorum {
			got = append(got, replica)
			if len(got) == quorum {
				cancel()
			}
		}
	}

	if len(got) < quorum {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, ErrQuorumNotReached
	}

	sort.Strings(got)
	return got, nil
}
```

## Walkthrough

For `["slow-1" "ok-a" "slow-2" "ok-b" "slow-3"]` with quorum 2, the two healthy replicas acknowledge and the collector reaches the threshold, calls `cancel()`, and the three stragglers — all parked on `<-ctx.Done()` inside `write` — return immediately with an error that is dropped on the floor. `wg.Wait()` then closes `acks`, the collector's `range` ends, and the caller gets `[ok-a ok-b]`.

The collector deliberately keeps ranging after quorum instead of breaking out. A `break` would leave the closer goroutine's `close` running against a channel nobody reads — harmless here only because the channel is buffered, but the drain also guarantees `wg.Wait()` has completed before the function returns, which is what makes "no goroutine outlives the call" true.

When every replica refuses, no acknowledgement is ever sent, `acks` closes empty, and the caller gets `ErrQuorumNotReached` after all 60 writes were genuinely attempted.

## Pitfalls

- Returning as soon as the counter hits quorum, without draining: the closer goroutine and any straggler outlive the call.
- An unbuffered `acks` channel: once the collector stops reading, a late acknowledgement blocks its goroutine forever.
- Treating a straggler's `context.Canceled` as a write failure and reporting it: quorum was reached, the write succeeded.
- Cancelling on the *first* acknowledgement out of habit: that is a race, not a quorum, and the record is under-replicated.
