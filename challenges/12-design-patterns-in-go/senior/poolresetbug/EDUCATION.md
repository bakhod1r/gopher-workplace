# The Header That Came Back

## The bug

`Reset` clears three of the four fields:

```go
func (r *Request) Reset() {
	r.Body = r.Body[:0]
	r.TenantID = ""
	r.Trace = r.Trace[:0]
	// Headers is never touched
}
```

`Headers` is a map. Nothing about `r.Body[:0]` or `r.TenantID = ""` reaches it, so
the map — and every credential in it — travels intact from one borrower to the
next.

## Why it looks correct

It was correct. When the pool was written, `Request` had three fields and the
reset cleared all three. `Headers` arrived later, in a change about routing, and
nothing in that change had any reason to mention the pool: no compiler error, no
failing test, no lint. A per-field reset silently becomes incomplete the moment
somebody widens the struct, and the reset is usually in a different file from the
person doing the widening.

The failure mode hides too. Requests are usually independent enough that a stale
`authorization` header is simply ignored, and reuse only happens when the pool
actually has a parked object — that is, under load. Low traffic, no bug.

## The fix

Zero the whole struct and put back only what the pool is keeping:

```go
func (r *Request) Reset() {
	body := r.Body[:0]
	trace := r.Trace[:0]
	*r = Request{Body: body, Trace: trace}
}
```

`*r = Request{...}` sets every field to its zero value, including fields that do
not exist yet. `Headers` becomes nil, and `AddHeader` already rebuilds it on
demand — so a reused request keeps working.

Clearing the map instead (`clear(r.Headers)`) also passes the tests and keeps the
map's allocated buckets, which is marginally faster. It is a defensible choice —
but it is the choice that decays, because it is still a per-field list.

## Walkthrough

`TestCredentialsDoNotCrossTenants` is the ticket. The first `Handle` sets
`authorization: Bearer acme-secret` and returns the request to the pool; the reset
leaves the map alone. The second `Handle` gets that very object back, sets
`TenantID = "globex"` — and reads acme's bearer token out of a struct it believes
it just received clean.

`TestHandleReturnsOnPanic` shows the reset placement is already right: the
deferred `Put` runs while the panic unwinds, so a crashing handler does not park a
dirty object. With the bug it parks a *partly* dirty one, which is worse — the
mechanism looks like it is working.

`TestHeadersAreUsableAfterReuse` guards the over-correction. Setting
`r.Headers = nil` is fine precisely because `AddHeader` lazily allocates; if it
did not, "clean" would have meant "unusable".

## Pitfalls

- `r.Headers = make(map[string]string)` in `Reset`: correct, but it allocates a
  map on every single request — the allocation the pool was added to avoid.
- `for k := range r.Headers { delete(r.Headers, k) }`: what `clear` does, spelled
  out; fine, still a per-field list.
- `r.Body = nil` instead of `r.Body[:0]`, which drops the grown array and turns
  the pool into an expensive `new`.
- Resetting in `Get` as well "to be safe" — harmless twice, but it hides which
  side of the loan actually owns the guarantee.
- Adding a fifth field later and updating only this list again. If the fix is not
  `*r = Request{}`-shaped, the next field repeats the incident.
- Assuming a rare, load-dependent, cross-customer symptom must be a concurrency
  bug. Pool reuse produces exactly that signature without a single race.
