# Invoice Retry Queue

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

Nightly billing charges a batch of invoices through a payment processor that intermittently declines with a retryable error. Rather than spinning on one stubborn invoice, the biller puts it back on the queue: everyone else gets a turn first, and only after `maxAttempts` is it written off to manual review.

## Task

Implement the stubbed function in [billingretry.go](billingretry.go) so that:

1. Each invoice is charged with `attempt` counting from 1.
2. A declined invoice goes to the **back** of the queue, not straight back into `charge`.
3. An invoice that exhausts `maxAttempts` lands in `failed`; `maxAttempts` of zero or less means one attempt.
4. `paid` and `failed` are in completion order and `nil` when empty.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  invoices inv1,inv2, maxAttempts 2, inv1 declines its first attempt
Output: paid [inv2 inv1], failed nil
```

**Example 2:**

```
Input:  invoices inv1, maxAttempts 2, processor always declines
Output: paid nil, failed [inv1]
```

**Example 3:**

```
Input:  invoices (none), maxAttempts 3
Output: paid nil, failed nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Buffered channel as a FIFO | A buffered channel preserves send order, which is what makes "back of the queue" a one-liner. |
| 2 | Capacity sizing | At most one entry per invoice is ever in flight, so `len(invoices)` capacity guarantees the re-queue send never blocks. |
| 3 | Self-feeding queue | The consumer is also the producer; the loop ends on an in-flight counter, not on `close`. |
| 4 | No close needed | Nobody `range`s this channel, so closing it would signal nothing. Ownership means knowing when *not* to close. |

## Hint

Fill a `chan pending` of capacity `len(invoices)` with attempt 1. Loop while an `inFlight` counter is above zero: receive, decrement, and on a decline either re-send (incrementing again) or record the failure.

## Validate

```bash
make verify
```
