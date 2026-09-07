# Tenant Usage Meter

## Intuition

`default` does not mean "otherwise, eventually" — it means "otherwise, immediately". In a loop that is supposed to wait for more work, a `default` arm converts every quiet microsecond into an exit, and the two real termination conditions never get a chance to fire.

## Approach

1. Read the arms: usage, done, and `default`.
2. `default` runs whenever the other two are not ready — the normal state of a bursty stream.
3. Delete the `default` arm so the `select` blocks until usage arrives or the period ends.

## Solution

```go
	for {
		select {
		case units, ok := <-usage:
			if !ok {
				return total
			}
			total += units
		case <-done:
			return total
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
		}
	}
```

## Walkthrough

The meter starts while the tenant happens to be idle. Neither the usage arm nor the done arm is ready, so the buggy version takes `default` and returns 0 — before the first burst has even been sent. The tenant is billed for nothing, and the producer's next send finds no receiver at all. Without `default`, the `select` parks until something happens: each burst is added, and the total is returned only when `usage` closes or the biller closes `done`.

## Pitfalls

- Replacing `default` with a `time.After` arm: the meter now ends after a fixed idle gap, which is a different (and usually wrong) billing rule.
- Keeping `default` and adding a spin — correct totals, one core burned per tenant.
- Treating a closed `usage` and an empty `usage` as the same thing; only comma-ok distinguishes them.
- Returning from the `done` arm without the total, losing the units already counted.
