# Chat Presence Sweeper

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

A chat room pushes "user joined" notices to every connected client. Sending one frame per join floods the socket during a raid, so the server sweeps on a ticker: each tick publishes everybody who joined during that window, as a single presence frame.

## Task

Implement the stubbed function in [presencesweeper.go](presencesweeper.go) so that:

1. Each tick publishes the users who joined since the previous tick, in join order.
2. A tick with nothing pending publishes nothing — no empty frames.
3. When `joins` closes, any pending users are published as a final snapshot.
4. A nil `ticks` channel disables sweeping, leaving at most one snapshot at the end.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  join a, join b, tick, join c, tick
Output: [[a b] [c]]
```

**Example 2:**

```
Input:  join a, tick, tick
Output: [[a]]
```

**Example 3:**

```
Input:  join a, join b, no ticks, close
Output: [[a b]]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Ticker as a `select` arm | `ticker.C` is an ordinary `<-chan time.Time`; time-based batching is just a second arm. |
| 2 | Nil channel disables an arm | A nil `ticks` blocks forever, so the tick case can never be chosen and the loop degrades to "collect until close". |
| 3 | Handing off a slice | Publishing must release the batch — set `pending = nil` so the next window allocates its own backing array. |
| 4 | Close is the final flush | `range`-style termination via comma-ok is also the last chance to publish; miss it and the tail is lost. |

## Hint

One `select`, two arms, and a `publish` closure that returns early when `pending` is empty and otherwise appends `pending` to the snapshots and resets it to `nil`.

## Validate

```bash
make verify
```
