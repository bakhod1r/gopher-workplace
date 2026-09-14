# The Queue That Restarts

## Intuition

A command queue is a list of side effects that have not happened yet. The queue's
only real job is to keep that list honest: once a command has run successfully, it
is no longer pending, and nothing may ever run it again.

The buggy `Run` keeps the list honest on exactly one of its two exits. The success
exit clears `q.pending`; the failure exit returns immediately and leaves the queue
byte-for-byte as it was. So "retry" does not mean "resume at the failure" — it means
"replay everything, including the commands that already charged the card".

There are two costs, and the smaller one is the one people notice first:

- **Correctness.** Every retry duplicates every side effect before the failure.
- **Complexity.** A queue of `n` commands where each fails once takes `n` attempts,
  each replaying a prefix that grows by one: `n²/2` executions instead of `2n`. At
  n=1,500 that is 1.1 million executions rather than 3,000.

The dial makes the second cost visible so the first cannot be dismissed as
theoretical. They are the same bug.

## Approach

1. Iterate with the index as well as the value — the index *is* the resume point.
2. On failure, drop the completed prefix: `q.pending = q.pending[i:]`. The failing
   command becomes the new head, so the next `Run` starts with it.
3. Return `n`, the count for this call, and the error.
4. The success path already clears the queue.

Re-slicing is O(1) and keeps the remaining commands in order. It does retain the
backing array of the dropped prefix; if the queue is long-lived and the prefix is
large, `q.pending = slices.Clone(q.pending[i:])` releases it at the cost of a copy.

## Solution

```go
func (q *Queue) Run() (int, error) {
	n := 0
	for i, c := range q.pending {
		if err := c.Execute(); err != nil {
			q.pending = q.pending[i:]
			return n, err
		}
		n++
	}
	q.pending = nil
	return n, nil
}
```

Note that `i == n` on the failure path, so `q.pending[n:]` is equally correct — the
number executed and the index of the failure are the same thing here, which is a
useful sanity check that the resume point is right.

## Walkthrough

Queue `a, b, c, d` where `c` fails once.

| call | executes | error | `q.pending` after |
|---|---|---|---|
| Run #1 (correct) | a, b, c | boom | `[c d]` |
| Run #2 (correct) | c, d | nil | `[]` |
| Run #1 (buggy) | a, b, c | boom | `[a b c d]` |
| Run #2 (buggy) | a, b, c, d | nil | `[]` |

The log tells the story: `a b c c d` versus `a b c a b c d`. `a` and `b` succeeded
and then ran a second time. Note also that the buggy second `Run` returns 4, not 2 —
the count is inflated by the replay, so `Drain`'s total silently over-reports how
much work the queue did.

The dial scales that shape up. `buildFlaky(n)` makes every command fail on its first
attempt, so attempt `k` reaches command `k` and dies. Correct: attempt `k` executes
one success (the previously-failed head) and one failure — `2n` executions, 2.9 ms at
n=1,500 and 5.5 ms at n=3,000, cleanly linear. Buggy: attempt `k` replays `k`
commands, giving 1,127,250 executions at n=1,500 and roughly a second of wall clock —
a hundred-fold over the ceiling, and quadrupling rather than doubling when `n`
doubles.

## Pitfalls

- Returning early on the error path without updating the queue — the whole bug, and
  it reads perfectly naturally because the success path *does* do its bookkeeping.
- `q.pending = q.pending[i+1:]`, which drops the failing command: the queue then
  skips work entirely, trading duplicates for silent loss.
- `q.pending = q.pending[n+1:]` or any off-by-one in the resume index; because the
  failure index and the success count coincide, an off-by-one here is easy to write
  and hard to see.
- Deleting from the front one element at a time inside the loop (`q.pending =
  q.pending[1:]` per command), which is correct but makes the range clause iterate a
  slice it is mutating.
- "Fixing" it by marking commands done with a flag on the command instead of
  removing them, which pushes idempotency into every command author's lap.
- Retrying inside `Run` itself: the contract is that `Run` stops at the first
  failure, so the caller can decide backoff, attempt budget, and whether to retry at
  all.
- Assuming retries are free because the commands "look" idempotent — the interface
  documents that they are not, and the duplicate charges are the proof.
- Testing only the fully-successful path, which never touches the buggy exit.
