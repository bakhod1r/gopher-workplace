# Price Tick Coalescer

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

The market data feed ticks far faster than the trading UI can repaint. Queueing every tick would build an ever-growing backlog and show prices that are already minutes old. A conflating stage sits in between: while the consumer is busy, newer ticks simply overwrite the one waiting, so the UI always paints the newest price.

## Task

Implement the stubbed function in [pricecoalesce.go](pricecoalesce.go) so that:

1. When the consumer keeps up, it sees every tick.
2. When it does not, a waiting tick is replaced by the newer one — nothing queues.
3. The final tick of the feed is always delivered, and no tick is delivered twice.
4. The output channel is closed once `in` is drained.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  q1, consumer reads immediately
Output: q1
```

**Example 2:**

```
Input:  q1,q2,q3 with nobody reading until the feed ends
Output: q3
```

**Example 3:**

```
Input:  (none)
Output: (nothing, channel closed)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Nil channel as a state flag | `ready` is nil when there is nothing to send, which disables the send arm instead of guarding it with an `if`. |
| 2 | Send and receive in one `select` | Offering the pending tick while still accepting new ones is what makes conflation possible. |
| 3 | One slot, not a queue | Overwriting `pending` is the whole policy: bounded memory, newest-wins. |
| 4 | Flush before closing | On close, a still-pending tick must be handed over before `close(out)` — that is the "last tick always arrives" guarantee. |

## Hint

Keep `pending Quote` and `ready chan Quote`. On a receive, set both (`ready = out`). On a successful `ready <- pending`, set `ready = nil`. When `in` closes, send `pending` if `ready != nil`, then return.

## Validate

```bash
make verify
```
