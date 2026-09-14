# The Queue That Restarts

**Level:** staff  
**Topic:** 12-design-patterns-in-go — command

## Context

The outbox runs queued commands in order and stops at the first failure, so no
command ever observes a half-applied predecessor. A supervisor retries the queue
until it drains. Since the retry loop shipped, finance has been reporting duplicate
charges and partners duplicate webhooks — never on the first attempt, always on a
queue that hit a transient error somewhere in the middle. On top of that, a batch
that used to drain in milliseconds now takes seconds once it is a few thousand
commands long.

Commands are **not** idempotent. Executing one twice is a defect, not a slowdown.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[commandqueuebug.go](commandqueuebug.go). Find it and fix it.

`Run` must:

- execute queued commands in order, stopping at the first error;
- remove every command that succeeded, so it is never executed again;
- leave the failing command and everything behind it queued, so the next `Run`
  resumes at exactly that point;
- return the number executed **on this call** plus the error that stopped it.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
q.Add(a, b, cFailsOnce, d)
q.Run()   => 2, boom
q.Run()   => 2, nil

Want executions: a b c c d
Got:             a b c a b c d      // a and b charged twice
```

**Example 2:**

```
q.Add(a, bFailsOnce, c)
q.Run()      => 1, boom
q.Pending()

Want: 2      // b and c
Got:  3      // a is still queued, ready to run again
```

**Example 3:**

```
q.Add(a, b, c)     // nothing fails
q.Run()      => 3, nil
q.Pending()  => 0     // already correct: a clean run empties the queue
```

## Difficulty dial

`TestDrainCostIsLinear` is graded. It drains 1,500 and then 3,000 commands, each of
which fails once and then succeeds, and requires:

- **exactly `2n` executions** — one failure and one success per command, at both
  sizes;
- the drain to finish under **60 ms** at n=1,500 and **120 ms** at n=3,000.

Two sizes are measured on purpose: a queue that resumes correctly scales linearly,
so doubling `n` roughly doubles the time. A queue that restarts from the front on
every requeue is quadratic — it performs over a million executions at n=1,500 and
blows the ceiling by more than an order of magnitude.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | A queued command is a pending side effect; delivery semantics are the whole contract. |
| 2 | **At-most-once vs at-least-once** | Non-idempotent commands make "retry the batch" and "retry the failure" completely different operations. |
| 3 | **Resumable iteration** | The queue must record *where* it stopped, not just *that* it stopped. |
| 4 | **Slice re-slicing** | `q.pending = q.pending[i:]` drops the completed prefix in O(1) and keeps the rest in order. |
| 5 | **Failure-path state** | The early return is the path that skips the bookkeeping — that is where this class of bug lives. |
| 6 | **Retry cost** | Restarting a batch turns a linear drain into a quadratic one; the duplicated work is also duplicated effects. |

## Hint

Compare the two exits from the loop. One of them updates `q.pending`.

## Validate

```bash
make verify
```
