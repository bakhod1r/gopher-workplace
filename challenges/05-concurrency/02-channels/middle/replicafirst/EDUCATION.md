# Fastest Replica Read

## Intuition

`select` races a fixed set of channels known at compile time. A hedged read races however many replicas the config lists, so the fan-in is built out of goroutines instead: one forwarder per replica, all feeding one collector. Buffering that collector is not an optimisation — it is what lets the losers exit.

## Approach

1. Return early when there are no replicas.
2. Create `replies` buffered to `len(replicas)`.
3. Per replica, a forwarder does a comma-ok receive and sends on a real answer.
4. A closer goroutine `wg.Wait()`s and closes `replies`.
5. One comma-ok receive from `replies` is the result.

## Solution

```go
func FirstReplicaReply(replicas ...<-chan string) (string, bool) {
	if len(replicas) == 0 {
		return "", false
	}

	replies := make(chan string, len(replicas))

	var wg sync.WaitGroup
	for _, replica := range replicas {
		wg.Add(1)
		go func(replica <-chan string) {
			defer wg.Done()
			if answer, ok := <-replica; ok {
				replies <- answer
			}
		}(replica)
	}

	go func() {
		wg.Wait()
		close(replies)
	}()

	answer, ok := <-replies
	return answer, ok
}
```

## Walkthrough

Three replicas: two closed, one answering `r2`. The two silent forwarders get `ok == false`, send nothing, and return. The third deposits `r2` into the buffer and returns. The caller's receive takes `r2` and reports `true` — it never waited on the losers. In the all-silent case nothing is ever deposited, `wg.Wait()` returns, `close(replies)` fires, and the caller's comma-ok receive yields `("", false)`.

## Pitfalls

- An unbuffered collector: every losing forwarder blocks on its send forever, one leaked goroutine per replica per read.
- Closing `replies` from a forwarder — the others then panic on send.
- Returning after the first receive with no closer goroutine at all: correct on the happy path, and a permanent block when every replica is silent.
- Dropping the comma-ok on the replica receive, which turns a closed replica into a fake empty answer that wins the race.
