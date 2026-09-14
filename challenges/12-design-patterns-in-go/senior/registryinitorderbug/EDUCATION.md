# Whichever init Ran First

## The bug

`SetFallback` resolves the name to a codec on the spot:

```go
r.fallbackName = name
r.fallback = r.codecs[name]     // whatever is registered *right now*
```

If the named codec has not registered yet, `r.codecs[name]` is a missing key: the
map yields the zero `Codec` — nil — and stores it. The registry now believes it
has no fallback, permanently, no matter what registers afterwards.

`resolveFallbackLocked` then faithfully reports the frozen answer.

## Why it looks correct

Resolving early is normally the *better* engineering instinct: fail at
configuration time rather than at use time, do the map lookup once instead of per
request. Both are good reflexes, and both are wrong when the configuration step
can run before the thing it names exists.

It also passes the obvious test. Everyone writes `Register` then `SetFallback` —
that is the order the doc examples use, the order that reads naturally, and the
order the author's own `init` happened to produce. The failing order only appears
when the registrations are spread across files and packages, which is exactly when
nobody is looking at them side by side.

And the failure is invisible at the point of the mistake. `r.codecs[name]` does
not report a miss; it hands back nil. The registry looks configured — `FallbackName`
even returns "noop" — while `Get` quietly reports nothing found.

## The fix

Store the name; resolve at use time:

```go
func (r *Registry) SetFallback(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fallbackName = name
}

func (r *Registry) resolveFallbackLocked() (Codec, bool) {
	if r.fallbackName == "" {
		return nil, false
	}
	c, ok := r.codecs[r.fallbackName]
	return c, ok
}
```

The comma-ok form does the rest: a name that never registers reports `false`
rather than a nil `Codec` that panics on the first `Encode`. The lookup happens
under the read lock that `Get` already holds, so it costs one map access per
fallback use.

The `fallback` field is now dead and can go — leaving it is how the early-bound
value creeps back in the next refactor.

## Walkthrough

`TestFallbackOrderDoesNotMatter` builds the same registry twice, once in each
order, and compares the results. With the bug the two disagree; with the fix they
cannot, because nothing is resolved until `Get`. That property — not the specific
codec — is what the pattern needs.

`TestLateRegistrationOfTheFallbackTakesEffect` shows the timing directly:
`Get("x")` reports false before `noop` registers and true afterwards, with no
reconfiguration in between. Under early binding the second call still returns
false, and the only way to recover would be to call `SetFallback` again — from
code that has no idea it needs to.

`TestFallbackNamingACodecThatNeverRegisters` is the case the comma-ok protects.
Returning the map's zero value would give callers a nil `Codec` with `ok == true`,
and the panic would surface inside `Encode`, one layer away from the mistake.

## Pitfalls

- Keeping the eager resolve *and* adding a lazy one: two sources of truth, and the
  stale one wins whenever it is non-nil.
- Returning `r.codecs[r.fallbackName], true` without the comma-ok, handing out a
  nil interface that panics later.
- Re-resolving from `Register` ("if this is the fallback name, fix the pointer"):
  it works, and it adds a rule every future mutation has to remember.
- Requiring `SetFallback` to be called after all registrations, documented in a
  comment. Nothing enforces it and `init` order is not the caller's to choose.
- Panicking in `SetFallback` when the name is unknown — that turns a legal
  ordering into a start-up crash.
- Resolving the fallback in `New()` from a constant name, which is the same early
  binding one step earlier.
