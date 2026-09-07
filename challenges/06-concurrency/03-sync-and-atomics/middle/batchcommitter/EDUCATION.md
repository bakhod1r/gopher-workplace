# Group-Commit Batcher

## Intuition

Two ideas carry this whole design.

The first is the **generation number**. A waiter needs to ask "is my work done yet?", and the answer has to survive being asked repeatedly after spurious wake-ups. A boolean cannot express it — it gets reused by the next batch. A monotone counter can: my record went into generation *G*, and it is out once `lastDone >= G`. Comparing two integers is a predicate that is always safe to re-evaluate.

The second is that **the leader is whoever shows up**. There is no flusher goroutine and no timer. If nothing is in flight, you flush; if something is, you wait for it and then, if your own generation still is not done, you flush the batch you are now part of. Light load degenerates to "everyone flushes immediately"; heavy load produces exactly as much batching as the arrival rate justifies.

## Approach

1. `NewCommitter`: `&Committer{flush: flush, gen: 1, lastDone: 0}`, then `c.cond = sync.NewCond(&c.mu)`.
2. `Add`: lock with `defer Unlock`; append the record; `myGen := c.gen`.
3. `for c.lastDone < myGen`: if `c.committing`, `Wait()` and `continue`.
4. Otherwise take leadership: `batch := c.pending`, `commitGen := c.gen`, `c.pending = nil`, `c.gen++`, `c.committing = true`.
5. `c.mu.Unlock()`; `c.flush(batch)`; `c.mu.Lock()`.
6. Count the batch and its records, `c.lastDone = commitGen`, `c.committing = false`, `c.cond.Broadcast()`, and let the `for` re-test.
7. Return `myGen`.

## Solution

```go
func NewCommitter(flush func(batch []string)) *Committer {
	c := &Committer{flush: flush, gen: 1, lastDone: 0}
	c.cond = sync.NewCond(&c.mu)
	return c
}

func (c *Committer) Add(record string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.pending = append(c.pending, record)
	myGen := c.gen

	for c.lastDone < myGen {
		if c.committing {
			c.cond.Wait()
			continue
		}
		// Become the leader for the current generation.
		batch := c.pending
		commitGen := c.gen
		c.pending = nil
		c.gen++
		c.committing = true

		c.mu.Unlock()
		c.flush(batch)
		c.mu.Lock()

		c.batches.Add(1)
		c.records.Add(int64(len(batch)))
		c.lastDone = commitGen
		c.committing = false
		c.cond.Broadcast()
	}
	return myGen
}
```

## Walkthrough

The grouping test makes the mechanism visible. A leader enters `Add("leader")`, finds `committing == false`, takes generation 1, advances `gen` to 2, and unlocks before calling `flush` — where the test holds it open.

- Nine followers now call `Add`. Each appends to `pending` (which the leader already emptied) and reads `myGen == 2`. `lastDone` is still 0, `committing` is true, so all nine `Wait`.
- The test releases the flush. The leader relocks, sets `lastDone = 1`, clears `committing`, and broadcasts. Its own loop re-tests `lastDone(1) < myGen(1)` — false — so it returns 1.
- All nine followers wake. `lastDone(1) < 2` is still true, but `committing` is now false, so the *first one to get the mutex* becomes the leader of generation 2 and takes all nine records as one batch.
- The other eight see `committing` true again and wait; when generation 2 completes they find `lastDone(2) < 2` false and return.

Two flushes for ten records. `Batches() == 2`, and every follower's `Add` returned only after the batch containing its record was flushed — which is what `TestCommitterAddReturnsAfterOwnFlush` verifies by checking the sink the instant `Add` returns.

## Pitfalls

- **Flushing while holding the mutex.** Correct, but it destroys the entire point: followers cannot even enqueue while the flush runs, so no batch ever grows beyond one record. It also deadlocks if `flush` ever calls back into `Add`.
- **Forgetting that `Unlock`/`Lock` around the flush invalidates everything you read.** Anything cached before the flush (like `len(c.pending)`) is stale afterwards; re-read it.
- **A boolean `done` flag instead of generations.** The next batch resets it, and a follower that wakes late reads the *following* batch's flag and returns before its own record is out.
- **`if c.committing { Wait() }` with no loop.** A woken follower must re-check both conditions; frequently it needs to become a leader itself, which only the loop lets it do.
- **`Signal` instead of `Broadcast`.** One follower wakes and returns; the other eight sleep through a completed generation forever.
- **Advancing `gen` without capturing `commitGen` first**, then setting `lastDone = c.gen` after the flush. That marks the *next* generation done and lets its writers return before they are flushed.
- **Reusing the `pending` slice** — `c.pending = c.pending[:0]` — while the leader is flushing it outside the lock. The followers then overwrite the batch the leader is writing out. Set it to `nil` and let `append` allocate a fresh one.
