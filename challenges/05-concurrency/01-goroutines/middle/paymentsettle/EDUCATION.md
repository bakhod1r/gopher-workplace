# Payment Settlement

## Intuition

`cleared += ch.Amount` looks atomic in the source and is not: the CPU loads, adds, and stores. Two goroutines interleaving those three steps lose an increment, and the ledger is short by a charge that the processor really did clear. `atomic.Int64.Add` collapses the three steps into one instruction the hardware will not interleave.

## Approach

1. Declare `clearedTotal` and `declinedCount` as `atomic.Int64`, plus a `sync.WaitGroup`.
2. One goroutine per charge, taking the `Charge` by value.
3. On a settlement error, `declinedCount.Add(1)` and return without touching the money.
4. Otherwise `clearedTotal.Add(int64(ch.Amount))`.
5. `wg.Wait()`, then `Load` both counters and convert to `int`.

## Solution

```go
// Package paymentsettle — Gopher Workplace challenge.
package paymentsettle

import (
	"sync"
	"sync/atomic"
)

type Charge struct {
	ID     string
	Amount int
}

func SettleCharges(charges []Charge, settle func(Charge) error) (cleared int, declined int) {
	var (
		clearedTotal  atomic.Int64
		declinedCount atomic.Int64
		wg            sync.WaitGroup
	)
	for _, ch := range charges {
		wg.Add(1)
		go func(ch Charge) {
			defer wg.Done()
			if err := settle(ch); err != nil {
				declinedCount.Add(1)
				return
			}
			clearedTotal.Add(int64(ch.Amount))
		}(ch)
	}
	wg.Wait()
	return int(clearedTotal.Load()), int(declinedCount.Load())
}
```

## Walkthrough

- `all_cleared` adds 500 and 250 in arbitrary order; addition is commutative, so the atomic total is deterministic even though the interleaving is not.
- `one_declined` proves the two paths are exclusive: the declined charge adds nothing to the money counter.
- `all_declined` leaves the amount counter at its zero value — no `Load` of an untouched atomic is ever undefined.
- `many_small_charges` spawns 200 goroutines onto one counter; a plain `+=` reliably loses increments here under `-race`.
- `no_charges` spawns nothing, and both counters read zero.

## Pitfalls

- `cleared += ch.Amount` on a captured variable: a textbook lost update, and `-race` fails the build.
- Mixing an atomic write with a plain read elsewhere — atomicity has to be used on both sides.
- Returning `int(clearedTotal.Load())` before `wg.Wait()`, which reports whatever had landed so far.
- Using `atomic.AddInt64(&x, n)` on a field that is not 64-bit aligned on 32-bit platforms; the `atomic.Int64` type has the alignment built in.
