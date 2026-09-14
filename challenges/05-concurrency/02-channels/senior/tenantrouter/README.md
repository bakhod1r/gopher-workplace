# Tenant Event Router

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

One event bus serves every tenant; the router delivers each event to that tenant's own channel. When a tenant's final event arrives, its subscription ends: the channel is closed so the tenant's consumer can retire, and any later stragglers for that tenant are dropped. Whatever is left open is closed when routing finishes.

Any tenant that sends a straggler after its final event brings the router down.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [tenantrouter.go](tenantrouter.go) so that:

1. Events are delivered to their tenant's channel, in order.
2. A tenant's channel is closed when its final event is delivered.
3. Events for a tenant whose subscription has ended are dropped.
4. Every channel is closed exactly once and `RouteEvents` never panics.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  events (a,p1),(a,p2 final),(a,p3)
Output: a receives p1,p2 and is closed; p3 dropped
```

**Example 2:**

```
Input:  events (a,p1) with no final event
Output: a receives p1 and is closed at the end
```

**Example 3:**

```
Input:  event for tenant b with no b route
Output: dropped
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | The routing table is the registry | Membership in the map is what "still subscribed" means; closing without removing leaves a dead entry live. |
| 2 | Send on a closed channel panics | The straggler lookup succeeds, so the router happily sends into a closed channel. |
| 3 | Double close, too | The trailing "close whatever is left" loop finds the same entry and closes it a second time. |
| 4 | One line, two failures | Removing the entry fixes both, which is why the registry and the lifecycle must agree. |

## Hint

After a route is closed, what does `routes[tenant]` still return?

## Validate

```bash
make verify
```
