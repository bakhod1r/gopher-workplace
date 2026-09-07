# Watch Registry

## Intuition

`context.AfterFunc(ctx, f)` attaches `f` to `ctx` and hands back a `stop func() bool`. That return value is the *only* handle on the registration. Until you call it, the callback — and the closure it captured — is reachable from the context, and the context is reachable from whatever holds it.

The planted bug deletes the registry's own map entry and drops `stop` on the floor. Functionally the subscription looks gone: `Len()` falls, nothing obviously breaks. But the parent context is still holding the callback, so two things accumulate invisibly: memory proportional to every subscription the process has ever seen, and a queue of callbacks that all fire the day the parent is finally cancelled.

This is why the bug is a staff-level one. Every functional test passes. Only scale — a long-lived parent and 100_000 short-lived subscriptions — makes it visible.

## Approach

1. Take the entry out of the map (already correct).
2. Call `stop()`, which detaches the callback from the context.
3. `stop` returns `true` if it prevented the callback from running and `false` if the callback has already started; either way the registration is gone, which is what matters here.

## Solution

```go
func (r *Registry) Unwatch(id string) {
	r.mu.Lock()
	stop, ok := r.stops[id]
	delete(r.stops, id)
	r.mu.Unlock()
	if !ok {
		return
	}
	stop()
}
```

## Walkthrough

- `unwatch_then_cancel` passes with the bug in place only by luck of timing? No — it fails immediately, because the stale registration fires the callback. That is the cheap signal.
- The real evidence is `TestUnwatchedSubscriptionsLeaveNoRegistration`: 100_000 subscriptions are watched and unwatched against one parent, and `Len()` reads 0 — the registry believes it is clean.
- Cancelling the parent then reveals the truth. With the bug, 100_000 callbacks run; the test settles on the goroutine count first (a bounded yield loop, never a sleep) and then reports the exact number of callbacks that should not have existed.
- With the fix, cancelling the parent is a no-op: nothing is attached, `Fired()` is 0, and the goroutine count never leaves its baseline.

## Pitfalls

- Treating `stop` as optional cleanup: it is the deregistration, not a hint.
- Calling `stop()` while holding the registry mutex — safe here, but it invites a lock-ordering problem the day the callback wants the same lock. Release first, as the fixed code does.
- Re-registering an id without stopping the previous registration; `Watch` already handles that, and the same reasoning applies.
- Assuming the garbage collector will clean up: the parent context is alive and holds a strong reference, which is precisely why nothing is collected.
