# Tenant Event Router

## Intuition

A closed channel is not a removed channel. The map still hands it out, the lookup still succeeds, and every subsequent line of code treats it as a live subscription. The registry has to be updated at the same moment as the lifecycle, or the two drift apart within one event.

## Approach

1. Note that `close(route)` ends the subscription but leaves the map entry.
2. A later event for that tenant finds the entry and sends — panic.
3. The trailing close loop finds it too and closes it again — panic.
4. `delete(routes, event.Tenant)` right after the close fixes both.

## Solution

```go
		if event.Final {
			close(route)
			// CHANGE CODE BELOW THIS LINE
			delete(routes, event.Tenant)
			// CHANGE CODE ABOVE THIS LINE
		}
```

## Walkthrough

Tenant `a` sends `p1`, then `p2` marked final, then a straggler `p3`. The buggy router delivers `p1` and `p2`, closes the channel, and on `p3` the map lookup succeeds — so it sends into a closed channel and panics. Even without a straggler it is broken: the trailing loop closes the same channel again. With the `delete`, `p3`'s lookup fails and hits the `continue`, and the trailing loop only sees tenants that never sent a final event.

## Pitfalls

- Tracking closed tenants in a second `map[string]bool`: it works, and now two structures must be kept in step for ever.
- Deleting without closing: the straggler is dropped, but the tenant's consumer ranges for ever.
- Deleting from `routes` while `range`ing that same map elsewhere — safe in Go, but only because deletion during range is defined; do not rely on it accidentally.
- Recovering from the panic: by then the router has already dropped an event and left a channel in an unknown state.
