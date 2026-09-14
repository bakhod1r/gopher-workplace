# One Question, Not a Thousand

## The bug

`Call` decides admission from the state alone and never claims the probe slot:

```go
state := b.stateLocked()
if state == Open {
	b.mu.Unlock()
	return ErrOpen
}
isProbe := state == HalfOpen     // "I am a probe" — but so is everybody else
b.calls++
b.mu.Unlock()
```

`stateLocked()` reports `HalfOpen` for *every* caller once the cooldown has
elapsed, because nothing records that a probe is already running. `b.probing` is
declared, is cleared in `record`, and is never set to `true`. So the whole backlog
is admitted simultaneously, each caller believing it is the probe.

## Why it looks correct

The state machine is complete and the transitions are right: it opens at the
threshold, half-opens after the cooldown, closes on a successful probe, reopens
on a failed one. Every sequential test passes — call, advance the clock, probe,
observe. That is how breakers are usually tested.

`isProbe` even reads like the guard. It is computed from the correct state, it is
threaded through to `record`, and `record` does the right thing with it. What is
missing is the *claim*: a check-and-set, under the lock, that turns "the breaker
is half-open" into "and I am the one asking".

The bug is also invisible under low traffic. One caller per cooldown behaves
perfectly. It needs a backlog — which is exactly what an open breaker has been
accumulating for the whole cooldown.

## The fix

Claim the slot under the lock:

```go
isProbe := false
if state == HalfOpen {
	if b.probing {
		b.mu.Unlock()
		return ErrOpen
	}
	b.probing = true
	isProbe = true
}
b.calls++
b.mu.Unlock()
```

The check and the set happen in one critical section, so exactly one caller wins;
everybody else sees `b.probing == true` and is refused. `record` clears the flag
whichever way the probe went, so the next cooldown window gets a fresh probe.

Note what stays outside the lock: `fn()`. The probe is a real network call, and
holding the breaker's mutex across it would serialise every other caller behind a
request that is, by definition, likely to be slow.

## Walkthrough

`TestOnlyOneProbeReachesTheUpstream` is the dial: 1000 goroutines released at once
into a half-open breaker. Under the bug all 1000 reach the upstream — the herd
that knocks the recovering service back over. With the fix, one does.

`TestSecondCallerIsRefusedWhileAProbeIsInFlight` makes the same point
deterministically. The probe blocks inside `fn`; while it is parked, `Probing()`
must be true and a second `Call` must return `ErrOpen`. The buggy version reports
`Probing() == false` and cheerfully admits the second caller, which is the whole
bug stated in two assertions.

`TestProbeSlotIsReleasedForTheNextWindow` guards the over-correction: a fix that
sets `probing = true` and never clears it would pass both tests above and then
refuse everything forever — a breaker permanently stuck open, which is worse than
the bug.

`TestFailedProbeRestartsTheCooldown` covers the other half of the recovery
protocol: after a failed probe the upstream must be left alone for another full
cooldown, not probed again immediately.

## Pitfalls

- Checking `b.probing` outside the lock and setting it inside: a data race, and
  two callers can both win.
- Using `atomic.Bool` with a separate `Load` then `Store` — the same race with
  atomics; it needs `CompareAndSwap`.
- Clearing `probing` only on the success path, so one failed probe wedges the
  breaker open forever.
- Holding `b.mu` across `fn()` to "keep it simple": every refused caller now
  blocks on the mutex instead of returning `ErrOpen` immediately, which defeats
  failing fast.
- Not releasing the slot when `fn` panics — worth a `defer` if panics are possible
  in your codebase.
- Letting a small number of probes through ("just 5, to get a signal"): defensible
  as a design, but it is a different contract, and 5× of a backlog is still a
  spike.
- Testing the breaker only sequentially. This bug is invisible without concurrent
  callers.
