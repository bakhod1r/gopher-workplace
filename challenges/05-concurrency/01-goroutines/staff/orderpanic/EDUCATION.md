# Order Panic

## Intuition

`recover` is not `catch`. There is no "resume where it blew up" and no "continue the loop". A panic unwinds the stack until it reaches a deferred call that recovers, and execution then continues *after the function that deferred it*. So the scope of the `defer` is the blast radius of the panic.

Registered once per goroutine, the recovery is at the granularity of the whole worker: order 5 panics, the stack unwinds out of the loop, and orders 6 through 12,500 in that range are never priced. Nothing crashes and nothing is logged as an error — the run reports success with a third of the book missing, which is far harder to notice than a crash would have been.

Registering the recovery per item makes the granularity one order. The loop keeps going because the loop was never unwound.

## Approach

1. Keep the goroutine-level `defer wg.Done()` where it is.
2. Inside the loop, call the risky work through an immediately-invoked closure.
3. Put the recovering `defer` inside that closure, so its scope is one iteration.
4. A recovered order leaves its price at the zero value and increments the poisoned counter.

## Solution

```go
// Package orderpanic — Gopher Workplace challenge.
package orderpanic

import (
	"sync"
	"sync/atomic"
)

// PriceOrders prices every order in the batch, splitting the batch into one
// contiguous range per worker. price is third-party code and panics on payloads
// it does not recognise: a poisoned order must cost exactly one result, never
// the rest of the range it happens to sit in.
//
// It returns the prices in order position and the number of orders that
// panicked.
//
// Examples:
//
//	PriceOrders([]string{"a", "bb"}, 1, price)     => [1 2], 0
//	PriceOrders([]string{"boom", "bb"}, 1, price)  => [0 2], 1
//	PriceOrders(nil, 4, price)                     => [], 0
func PriceOrders(orders []string, workers int, price func(string) int) ([]int, int) {
	if len(orders) == 0 || workers <= 0 {
		return nil, 0
	}

	prices := make([]int, len(orders))
	var poisoned int64
	var wg sync.WaitGroup

	chunk := (len(orders) + workers - 1) / workers
	for start := 0; start < len(orders); start += chunk {
		end := start + chunk
		if end > len(orders) {
			end = len(orders)
		}

		wg.Add(1)
		go func(from, to int) {
			defer wg.Done()
			for i := from; i < to; i++ {
				func() {
					defer func() {
						if r := recover(); r != nil {
							atomic.AddInt64(&poisoned, 1)
						}
					}()
					prices[i] = price(orders[i])
				}()
			}
		}(start, end)
	}

	wg.Wait()
	return prices, int(poisoned)
}
```

## Walkthrough

- `poison_last_in_range` passes with the bug in place: the panic happens on the final order of the range, so there is nothing left to lose. That is the shape of the unit test somebody wrote before shipping this.
- `poison_first` and `two_poisons` fail immediately — the first bad order swallows everything behind it, and the second poison is never even reached, so the count comes back as 1 instead of 2.
- `TestPriceOrdersUnderLoad` is the production shape: 100,000 orders, ten poisoned, eight workers. The buggy version leaves roughly 70,000 orders unpriced and reports a poisoned count far below ten, because each affected worker stops at its first bad payload.
- After the fix, each order runs inside its own closure. The panic unwinds exactly that closure, the deferred `recover` counts it, and the very next iteration proceeds.
- Writes to `prices[i]` from different goroutines target distinct indices, so no lock is needed; `wg.Wait()` orders the caller's read of the whole slice.

## Pitfalls

- Registering the recovery in the parent goroutine, which cannot see a child's panic at all — the process dies.
- Recovering and dropping the value, so a poisoned payload is indistinguishable from an order priced at zero.
- Re-panicking after counting, which puts you back where you started one frame up.
- Wrapping the loop body in an inline `defer` without an inner function. A `defer` inside a loop still belongs to the enclosing function, so the scope — and the blast radius — is unchanged; it just runs later.
- Treating "no crash" as "handled". A recovered panic that silently truncates the output is a data-integrity bug wearing a clean exit code.
