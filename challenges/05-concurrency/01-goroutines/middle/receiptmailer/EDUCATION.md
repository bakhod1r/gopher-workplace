# Receipt Mailer

## Intuition

The natural instinct — a mutex around an `[]error` you append to — throws away exactly the thing finance asked for: order. A slice sized `len(orders)` gives every goroutine a private slot at a fixed address, so ordering comes free and the lock disappears.

## Approach

1. `errs := make([]error, len(orders))`.
2. A goroutine per order that writes `errs[i] = mail(order)` and nothing else.
3. `wg.Wait()`.
4. `return errors.Join(errs...)` — nil in, nil out.

## Solution

```go
// Package receiptmailer — Gopher Workplace challenge.
package receiptmailer

import (
	"errors"
	"sync"
)

func MailReceipts(orders []string, mail func(order string) error) error {
	errs := make([]error, len(orders))
	var wg sync.WaitGroup
	for i, order := range orders {
		wg.Add(1)
		go func(i int, order string) {
			defer wg.Done()
			errs[i] = mail(order)
		}(i, order)
	}
	wg.Wait()
	return errors.Join(errs...)
}
```

## Walkthrough

- `all_delivered` fills the slice with nils; `Join` sees nothing to join and returns nil, which is why the caller can test `err != nil` normally.
- `first_and_last_bounce` proves the ordering guarantee: the joined message lists `a-bad` before `z-bad` because slot 0 precedes slot 2, not because it finished first.
- `every_order_bounces` still calls `mail` twice — fail-slow, not fail-fast.
- `no_orders` builds a zero-length slice, spawns nothing, and `Join()` with no arguments is nil.

## Pitfalls

- Appending under a mutex: correct but order-scrambled, and the test will catch it.
- Returning early on the first error, leaving later goroutines running against a returned function — a leak and a lost receipt.
- Wrapping with `fmt.Errorf("%w", ...)` in a loop, which flattens the parts into one line and loses `errors.Is` on the others.
- Sizing the slice with `make([]error, 0, len(orders))` and then indexing it — that panics; length, not capacity, is what makes the slots exist.
