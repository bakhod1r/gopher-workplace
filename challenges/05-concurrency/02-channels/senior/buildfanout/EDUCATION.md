# Build Log Follower Stream

## Intuition

`defer close(out)` is a whole-function guarantee. Any `close(out)` written inside the body is therefore a *second* close, and the only reason the code looks plausible is that the cancel path is rare in development and common in production.

## Approach

1. Read the top of the function: `defer close(out)` is already registered.
2. The cancel arm closes and returns — the deferred close then runs on a closed channel.
3. Delete the explicit close and keep the `return`.

## Solution

```go
		case <-cancel:
			// CHANGE CODE BELOW THIS LINE
			return
			// CHANGE CODE ABOVE THIS LINE
		}
```

## Walkthrough

The follower disconnects, so `cancel` is closed and `out` has no reader. The send arm can never be ready and the cancel arm always is, so the `select` deterministically takes the cancel branch: the buggy version closes `out`, returns, and the deferred close panics with "close of closed channel". With the explicit close removed, the `return` unwinds through the single deferred close, the follower's `range` ends cleanly, and the uncancelled path is unchanged.

## Pitfalls

- Deleting the `defer` and closing in both branches instead: two sites to keep correct, and the empty-`lines` path is easy to miss.
- `break` in place of `return`: it leaves the `select`, not the loop, so the stream keeps trying to send to a follower who has gone.
- Adding a `closed bool` guard, which makes the double close silent rather than absent.
- Assuming the send arm might win the race and "usually" avoid the panic — with no reader it never can, and even if it could, a race that panics half the time is not a fix.
