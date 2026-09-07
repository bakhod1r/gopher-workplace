# Invoice Retry Queue

## Intuition

A retry queue is a work queue that can grow while you drain it. `range` cannot drive that loop — there is no point at which the producer is finished, because the consumer *is* the producer. The termination condition is a count of outstanding work, and the channel just keeps the order fair.

## Approach

1. Handle the empty batch; clamp `maxAttempts` to at least 1.
2. Make `queue` with capacity `len(invoices)` and seed every invoice at attempt 1.
3. Loop while `inFlight > 0`: receive one item and decrement.
4. Success → `paid`. Decline with attempts left → re-send and increment. Otherwise → `failed`.

## Solution

```go
type pending struct {
	invoice string
	attempt int
}

func RetryInvoices(invoices []string, maxAttempts int, charge func(invoice string, attempt int) bool) (paid, failed []string) {
	if len(invoices) == 0 {
		return nil, nil
	}
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	queue := make(chan pending, len(invoices))
	for _, inv := range invoices {
		queue <- pending{invoice: inv, attempt: 1}
	}

	for inFlight := len(invoices); inFlight > 0; {
		p := <-queue
		inFlight--

		switch {
		case charge(p.invoice, p.attempt):
			paid = append(paid, p.invoice)
		case p.attempt < maxAttempts:
			queue <- pending{invoice: p.invoice, attempt: p.attempt + 1}
			inFlight++
		default:
			failed = append(failed, p.invoice)
		}
	}

	return paid, failed
}
```

## Walkthrough

`inv1,inv2` with `maxAttempts 2`, and `inv1` declines once. The queue holds both at attempt 1. `inv1` comes out, is declined, and goes back as attempt 2 — the buffer already freed its slot, so the send cannot block. `inv2` comes out next and is paid. Then `inv1` returns at attempt 2, succeeds, and `paid` reads `[inv2 inv1]` — the queue, not the retry policy, decided the order.

## Pitfalls

- Sizing the buffer smaller than the batch: the re-queue send blocks with nobody left to receive — deadlock.
- Retrying inline in an inner loop: correct totals, wrong fairness, and one bad invoice starves the batch.
- Ending the loop when the channel "looks empty" via `len(queue)`: an item currently being charged is in neither the channel nor the results.
- `close(queue)` at the end out of habit — the loop already terminated, and a close here buys nothing.
