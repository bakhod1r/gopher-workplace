# Lazy TLS Certificate Rotator

## Intuition

Three jobs, and the instinct to solve all of them with one mutex is what makes this interesting to get right.

**Reading** happens on every handshake. It must be a single atomic load of a pointer — no lock, no contention between connections. **The first mint** must happen exactly once even if a thousand connections arrive simultaneously at start-up, and every one of those callers must *wait* for it rather than getting a nil certificate. That second half is why `sync.Once` is the tool and not a CAS: `Do` blocks all the other callers until the body has completed. **Subsequent rotations** need mutual exclusion so two renewals cannot interleave their "take a serial, publish" steps — a plain mutex, taken only by writers, so readers never feel it.

The three compose cleanly because each guards a different thing: `Once` guards the *first* value's creation, the mutex guards the *sequence* of later values, and the atomic pointer guards *publication* of whichever value is current.

## Approach

1. `NewRotator`: `&Rotator{issue: issue}` — nothing minted.
2. `Current`: `r.once.Do(func() { c := r.issue(r.nextSer.Add(1)); r.cur.Store(&c) })`, then `return *r.cur.Load()`.
3. `Rotate`: call `r.Current()` first so the `Once` has definitely fired; then `r.mu.Lock()` with `defer Unlock`; `c := r.issue(r.nextSer.Add(1))`; `r.cur.Store(&c)`; `r.rotations.Add(1)`; return `c`.

## Solution

```go
func NewRotator(issue func(serial int64) Cert) *Rotator {
	return &Rotator{issue: issue}
}

func (r *Rotator) Current() Cert {
	r.once.Do(func() {
		c := r.issue(r.nextSer.Add(1))
		r.cur.Store(&c)
	})
	return *r.cur.Load()
}

func (r *Rotator) Rotate() Cert {
	r.Current() // make sure the lazy first certificate exists

	r.mu.Lock()
	defer r.mu.Unlock()

	c := r.issue(r.nextSer.Add(1))
	r.cur.Store(&c)
	r.rotations.Add(1)
	return c
}
```

## Walkthrough

Sixty-four connections hit a cold rotator at once:

- All sixty-four enter `once.Do`. One runs the body; the other sixty-three *block inside `Do`* — not skipping it, not spinning — until the body returns.
- By the time any of them proceeds, `r.cur` holds the certificate, so all sixty-four load a non-nil pointer and see serial 1. `issue` ran exactly once, which is the whole point when minting is expensive.

Eight renewal goroutines then rotate fifteen times each:

- Each takes the mutex, so `nextSer.Add(1)` and the matching `Store` happen as one unit. Serial 7's certificate is always the one published by the rotation that took serial 7.
- The test collects every returned serial and asserts they are distinct and contiguous from 2 to 121, and that each certificate's PEM matches its own serial. Drop the mutex and two rotations can take serials 7 and 8 and then publish in the other order — the newer certificate is silently replaced by the older one, and a client is handed a certificate that is about to expire.

`TestRotatorHandshakesDuringRotation` runs 3,200 reads against 40 rotations and checks each read is *coherent* (PEM matches serial) and that the newest certificate is the one in force at the end. Readers never block, and never observe a half-published certificate, because publication is a single pointer store.

## Pitfalls

- **Guarding `Current` with the mutex.** Correct, and it turns the busiest read in the process into a contention point — the reason for the atomic pointer in the first place.
- **Replacing `Once` with `if r.cur.Load() == nil { … }`.** Several goroutines see nil and each mints an expensive certificate; all but one is wasted, and the serials go out of order.
- **CAS instead of `Once` for the first mint.** CAS elects a winner but does not make the losers *wait* — they carry on with a nil pointer and dereference it.
- **`Rotate` not ensuring the `Once` has fired.** The rotation publishes serial 1, and a later `Current` runs the `Once` body, mints serial 2, and overwrites the certificate that was already in force — a rotation that goes backwards.
- **Taking the serial outside the mutex.** The number and the publication drift apart, so certificates are published in a different order than they were minted.
- **Storing `&c` where `c` is reused across iterations.** Each iteration must have its own variable, or every published pointer aliases the same struct and readers see whichever value was written last.
- **Returning `*Cert` from `Current`.** Every handshake would then share one mutable struct; return the dereferenced copy.
- **Copying the `Rotator`.** It holds a `Once`, a `Mutex` and atomics — a copy has forgotten the `Once` fired, and `go vet` rejects it.
