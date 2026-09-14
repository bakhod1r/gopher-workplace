# Cart Lock

## Intuition

`defer c.mu.Unlock()` at the top of a function is a promise that the lock is released on *every* path, including the early returns. Adding a manual `Unlock` to one of those paths does not make it safer; it releases the mutex twice — once by hand and once by the deferred call — and a second `Unlock` on a free mutex is a fatal runtime error.

The asymmetry in the buggy code is the tell: two error branches, structurally identical, and only one of them unlocks. Whichever style you pick, both branches must follow it.

## Approach

1. Note the `defer c.mu.Unlock()` at the top of `Add`.
2. Note that `ErrBadQuantity` returns without unlocking — correct, because the `defer` handles it.
3. Delete the manual `c.mu.Unlock()` from the checkout branch so it matches.

## Solution

```go
func (c *Cart) Add(item Item) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if item.Qty <= 0 {
		return ErrBadQuantity
	}
	if c.checkout {
		return ErrCheckedOut
	}
	c.items = append(c.items, item)
	return nil
}
```

## Walkthrough

- Everything that never reaches the checkout branch passes with the bug — including `zero_quantity`, which returns first.
- `checked_out_cart` hits it: the branch unlocks, returns, and the deferred unlock then fires on a free mutex, aborting the binary with `fatal error: sync: unlock of unlocked mutex`.
- `TestAddAfterCheckoutIsSafe` repeats the refusal five times, which is what real clients do while a payment sheet loads.
- `TestConcurrentShoppers` shows the second symptom: with the lock released twice, two goroutines can be inside `append` at once, so the basket contents are corrupted rather than merely wrong.

## Pitfalls

- Mixing `defer` with manual unlocks "just on this branch" — the origin of nearly every double unlock.
- Trying to `recover` the crash: a fatal error is not a panic and there is nothing to recover.
- Removing the `defer` and unlocking manually on all three paths: correct, but one future `return` away from a leak.
- Treating the checkout flag as read-only and skipping the lock for it: that is a data race with `Checkout`.
