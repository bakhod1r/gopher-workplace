# Cancel the Stragglers Once Quorum Is Reached

## Intuition

Most cancellation examples are about failure. This one is about success arriving early. The write is durable the moment the second replica acknowledges; everything the third replica does after that is latency the caller pays for nothing. Cancelling is how you convert "we have enough" into "everybody can stop".

The structural detail that makes it safe is the buffered channel. The stragglers' goroutines outlive the function call — they wake up on the cancellation, produce a result, and try to send it into a channel nobody is reading any more. With an unbuffered channel that send blocks forever and the goroutine leaks. Sized for the whole fan-out, every goroutine can always finish.

## Approach

1. Guard on `ctx.Err()`, and refuse a quorum larger than the replica set.
2. `writeCtx, cancel := context.WithCancel(ctx)`; `defer cancel()`.
3. `results := make(chan error, len(replicas))`; one goroutine per replica sending `write(writeCtx, replica)`.
4. Read exactly `len(replicas)` results, counting the nil ones; on reaching quorum, `cancel()` and return.
5. Falling out of the loop means quorum was never reached: return `(acks, ErrNoQuorum)`.

## Solution

```go
import (
	"context"
	"errors"
)

// WriteReplica commits the record to one storage replica.
type WriteReplica func(ctx context.Context, replica string) error

var (
	// ErrQuorumUnreachable reports a quorum larger than the replica set: the
	// write could never have succeeded and is refused before it starts.
	ErrQuorumUnreachable = errors.New("quorum larger than replica set")
	// ErrNoQuorum reports that too few replicas acknowledged the write.
	ErrNoQuorum = errors.New("write did not reach quorum")
)

// WriteWithQuorum commits a record to every replica at once but only waits for
// as many acknowledgements as the durability policy requires. The moment the
// quorum is reached the shared context is cancelled, so the stragglers stop
// blocking on a write whose outcome is already decided — they will catch up
// through replication.
//
// It returns the number of acknowledgements collected. A write that cannot
// reach quorum returns ErrNoQuorum after every replica has reported, and a
// finished caller context returns ctx.Err() with nothing written.
//
// Examples:
//
//	WriteWithQuorum(ctx, [a, b, c], 2, write)          => 2, nil
//	WriteWithQuorum(ctx, [a, b, c], 2, write failing on b and c) => 1, ErrNoQuorum
//	WriteWithQuorum(ctx, [a, b], 3, write)             => 0, ErrQuorumUnreachable
func WriteWithQuorum(ctx context.Context, replicas []string, quorum int, write WriteReplica) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if quorum > len(replicas) {
		return 0, ErrQuorumUnreachable
	}

	writeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, len(replicas))
	for _, replica := range replicas {
		go func() {
			results <- write(writeCtx, replica)
		}()
	}

	acks := 0
	for range replicas {
		if err := <-results; err == nil {
			acks++
			if acks >= quorum {
				cancel()
				return acks, nil
			}
		}
	}

	return acks, ErrNoQuorum
}
```

## Walkthrough

- **Two of three.** The loop stops the instant the second acknowledgement arrives, so the returned count is exactly the quorum even if all three replicas would eventually have acked. Anything else would make the result depend on scheduling.
- **A slow replica.** Two fast replicas ack, `cancel()` fires, and the straggler — parked on `<-wctx.Done()` — wakes and returns. The test proves that happened by receiving from a channel the straggler writes to, rather than by sleeping and hoping.
- **Too few acknowledgements.** With two hard failures the loop drains all three results and reports `(1, ErrNoQuorum)`. The count is still useful: one replica does hold the record, which matters for repair.
- **Impossible quorum.** Refused up front. Sending a write you know cannot satisfy the policy just burns IO on every node before failing.
- **Dead caller.** Nothing is started. The `defer cancel()` still runs on every path, including the early return after quorum, where calling `cancel` twice is harmless.

## Pitfalls

- An unbuffered results channel: after an early return nobody receives, so each remaining goroutine blocks forever on its send — a leak per abandoned write, invisible until a heap profile.
- Reading only `quorum` results and returning without cancelling: the stragglers keep going, holding connections and locks for a write nobody is waiting on.
- Counting an error as an acknowledgement — `context.Canceled` from a straggler is not durability.
- Returning `ErrNoQuorum` as soon as one replica fails: with three replicas and a quorum of two, one failure is still a success.
- Capturing the loop variable into the goroutine on a pre-1.22 toolchain, where every goroutine writes to the last replica.
