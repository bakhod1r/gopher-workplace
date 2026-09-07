# Balance Gate

## Intuition

A condition variable tells a waiter that something changed, never that the thing it wants has happened. With a compound predicate — unfrozen *and* enough money — the gap between those two statements gets wide: a settlement of 10 legitimately broadcasts, and a worker waiting for 100 has learned nothing useful.

An `if` treats the broadcast as authorisation. The worker subtracts 100 from a float holding 30, the treasury goes to −70, and a payment leaves the building that no money backs. The `for` loop is what converts "something changed" back into "my condition holds".

## Approach

1. Write the predicate the caller is waiting for: `!frozen && balance >= amount`.
2. Loop while its negation holds: `for t.frozen || t.balance < amount { t.cond.Wait() }`.
3. Leave `Settle`, `Freeze` and `Unfreeze` alone — broadcasting on every state change is correct precisely *because* the waiters re-check.

## Solution

```go
func (t *Treasury) Payout(amount int64) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.waiting.Add(1)
	for t.frozen || t.balance < amount {
		t.cond.Wait()
	}
	t.waiting.Add(-1)
	t.balance -= amount
	return t.balance
}
```

## Walkthrough

- `TestPayoutWithFunds` never parks a worker, so every case passes with the bug — the money was already there.
- `TestPartialSettlementDoesNotRelease` parks a payout of 100 on an empty float (confirmed through the `Waiting` gauge, spinning rather than sleeping), then settles 10 and 20. With the `if`, the worker wakes on the first broadcast and takes 100 from a float of 10; the bounded window catches the negative balance and names it.
- After the fix the worker sleeps through both partial settlements and is released by the third, which finally covers it — returning a remaining balance of exactly 0.
- `TestFreezeHoldsPayouts` exercises the other half of the predicate: money available, treasury frozen, and the payout must still wait for `Unfreeze`.

## Pitfalls

- `if` instead of `for` — invisible until a state change wakes a waiter it does not satisfy.
- Re-checking only one half of a compound predicate, which trades one early release for another.
- Switching the broadcasts to `Signal` to make the `if` "work": the wrong waiter gets woken and the rest sleep through the settlement.
- Checking the balance before taking the lock: the value is stale the instant you have it.
