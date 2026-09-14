# Market Feed Failover

## Intuition

Nil channels are a feature — used deliberately, they switch a `select` arm off. Used accidentally, they are the quietest deadlock in the language: no panic, no error, just a goroutine parked forever on a channel that can never deliver.

## Approach

1. Trace `active`: it is declared with no value, so it is nil.
2. The first receive on it blocks forever, which is why nothing is ever read.
3. Initialise it to the primary feed; the failover logic below already handles the rest.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	active := primary
	// CHANGE CODE ABOVE THIS LINE

	spare := standby
```

## Walkthrough

With the fix, ticks flow from the primary while `spare` holds the standby. When the primary closes, the comma-ok receive yields `ok == false`; `spare` is non-nil, so `active` becomes the standby and `spare` becomes nil — that nil is the marker that there is nothing left to fall back to. When the standby closes too, the same branch sees `spare == nil` and returns everything read. The buggy version never even reaches this logic: it parks on the very first receive.

## Pitfalls

- Confusing "nil channel" with "closed channel": a closed channel is *always* ready and yields zero values; a nil one is never ready at all.
- Fixing it by removing the failover and reading `primary` directly — the standby ticks are then lost.
- Setting `spare = nil` before the switch, which makes the failover unreachable.
- Wrapping the receive in a `select` with a `default` to "avoid the block": the loop then spins and returns an empty result.
