# Breaker Half-open

## Intuition

`time.Since(b.openedAt) < b.cooldown` is a question about the *clock*, and the clock gives the same answer to everyone who asks. Once the cooldown has elapsed, all two hundred queued callers are admitted at the same instant — the breaker's protection ends exactly when the backend is at its most fragile, and the recovery attempt becomes the second outage.

Half-open has to be a state the breaker *holds*, not a condition it recomputes. The `probing` flag already exists and is already cleared in `Do` after the call returns; `admit` simply never sets it as a gate. Checking and setting it inside the same critical section makes the admission decision atomic: exactly one caller finds `probing == false`, flips it, and goes through; everyone else keeps getting `ErrOpen` until the probe reports back.

## Approach

1. After the cooldown check, look at `b.probing`.
2. If a probe is already in flight, reject with `ErrOpen`.
3. Otherwise set `b.probing` and admit this caller — both under the lock that is already held.

## Solution

```go
// The cooldown has passed: admit exactly one probe, and keep rejecting the
// rest until it reports back.
if b.probing {
	return ErrOpen
}
b.probing = true
return nil
```

## Walkthrough

- The closed and open cases pass with the bug — the defect lives only in the half-open transition.
- `TestHalfOpenAdmitsOneProbe` is the discriminator: 200 callers released together, with an `inFlight` gauge that fails the moment two probes overlap and a total probe count that catches a fix admitting them one after another.
- It also asserts that *someone* was rejected, so "admit everybody sequentially" does not pass.
- `TestSuccessfulProbeClosesTheBreaker` and `TestFailedProbeReopens` pin both outcomes of the probe, which is what makes the flag's clearing in `Do` load-bearing.
- `Do` clears `probing` unconditionally after the call, so a failed probe leaves the breaker open but probe-able again after the next cooldown.

## Pitfalls

- Deriving half-open admission from elapsed time alone — the defect here.
- Setting the flag outside the lock that read it: a check-then-act race that lets several probes through under precisely the load this protects against.
- Forgetting to clear `probing` on the failure path: the breaker never probes again and the outage becomes permanent.
- Admitting a fraction of traffic instead of one request: a valid design (gradual recovery), and it is not what this contract promises.
