# Lease Keeper

## Intuition

`context.AfterFunc` returns `stop func() bool`, and the boolean is the whole protocol. `true` means "I got there first: the callback will not run, so whatever it was going to do is now your responsibility." `false` means "too late: the callback has already run or is running right now, so do nothing."

That single bit arbitrates between the two paths that can end a lease. The planted bug calls `stop()` for its side effect and then releases unconditionally, so when cancellation got there first the slot is returned twice: once by the hook, once by `Close`.

A doubled release is worse than a leak. A leaked slot shrinks the pool and shows up as saturation. A doubled slot is handed to a second request while the first still believes it owns it, and the symptom is two requests reading each other's bytes.

## Approach

1. Call `stop()` and keep the answer.
2. Release only when it reports `true` — you prevented the hook, so you own the cleanup.
3. Do nothing on `false`; the hook has it. This also makes a second `Close` a no-op for free.

## Solution

```go
func (l *Lease) Close() {
	if l.stop() {
		l.release()
	}
}
```

## Walkthrough

- `close_only` passes with the bug: no cancellation, so only one path runs.
- `cancel_then_close` is the discriminator — the hook releases, then `Close` releases again, and `Released()` reads 2.
- `close_twice` catches the other half: without the guard, the second `Close` releases a slot the lease no longer holds.
- The pressure test closes 100_000 leases normally and *then* cancels the parent, which is exactly what a server shutdown does to requests that already finished. The pool must see 100_000 releases, not 200_000.
- Every wait is a bounded yield loop, so a hook that never runs is reported rather than hung on.

## Pitfalls

- Ignoring `stop()`'s result and adding a `sync.Once` around `release` instead: it works, and it hides the fact that the standard library already told you the answer.
- Calling `release()` before `stop()`, which reverses the race rather than resolving it.
- Assuming the hook cannot run concurrently with `Close`: it can, which is exactly why `stop` reports `false` when the callback is already in flight.
- Treating `Released() == 2` as a cosmetic counting bug — it is a real double return of a real resource.
