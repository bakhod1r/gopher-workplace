# Fulfilment Lane Drain

## Intuition

Closing a channel does not make it quiet — it makes it permanently loud. A closed channel is ready to receive from on every iteration, instantly, for ever. In a `select` loop that means the closed arm competes endlessly with the live one, and the loop condition that was meant to end the drain never becomes false.

## Approach

1. Look at what the standard lane does on `!ok`: it sets `standard = nil`.
2. A nil channel arm is never ready, so it retires cleanly from the `select`.
3. Do the same for `express`, then `continue`.

## Solution

```go
		case order, ok := <-express:
			if !ok {
				// CHANGE CODE BELOW THIS LINE
				express = nil
				continue
				// CHANGE CODE ABOVE THIS LINE
			}
			orders = append(orders, order)
```

## Walkthrough

With the express lane closed and two orders in standard, the buggy loop spins: each iteration the express arm is ready with a zero value, `continue` runs, and `express != nil` is still true. Standard may occasionally win the coin flip, but the loop can never terminate — it burns a core until the process is killed. Nil-ing `express` removes the arm entirely; the remaining iterations drain standard, that arm nils itself on close, the loop condition goes false, and the drain returns.

## Pitfalls

- `break` instead of `express = nil`: `break` leaves the `select`, not the `for`, so the spin continues.
- `return orders` on the express close, which drops everything still queued in the standard lane.
- Counting closes in a separate variable while leaving the arms live — the loop keeps selecting the closed arm regardless.
- Assuming `select` is fair enough to make progress anyway: fairness among *ready* arms does not help when one arm is always ready and does nothing.
