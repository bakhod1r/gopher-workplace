# Taking a name back

## Intuition

Adding removal to a registry changes two things that look unrelated but are the
same thing: a name is now a *lease*, not a permanent claim, and every read has to
tolerate the entry disappearing. Go's map gives most of that for free —
`delete` of a missing key is a no-op, and the comma-ok read is the only way to
learn whether something was there.

The lock discipline is the other half. `Register` and `Unregister` mutate, so they
take `Lock`; `Lookup`, `Len` and `Names` only read, so they take `RLock` and run
concurrently with each other. What must not happen is a decision made under one
lock and acted on under another — between the unlock and the relock the map can
change, and the decision is about a registry that no longer exists.

## Approach

1. `Register`: validate `name != ""` and `c != nil` first (no lock needed), then
   `Lock`, comma-ok read for `ErrDuplicate`, assign, unlock.
2. `Unregister`: `Lock`; comma-ok read; `delete` only if present; return the bool.
3. `Lookup`: `RLock`, comma-ok read, return both.
4. `Len`: `RLock`, `len(r.codecs)`.
5. `Names`: `RLock`, `slices.Sorted(maps.Keys(r.codecs))`… but that returns nil for
   an empty map, so start from `make([]string, 0, len(r.codecs))`, append, `slices.Sort`.
6. `Encode`: `Lookup`, `ErrNotFound` on a miss, otherwise `c.Encode(s), nil`. Note
   it calls the codec *after* the lock is released — see the pitfalls.

## Solution

```go
func (r *Registry) Register(name string, c Codec) error {
	if name == "" {
		return ErrEmptyName
	}
	if c == nil {
		return ErrNilCodec
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.codecs[name]; ok {
		return ErrDuplicate
	}
	r.codecs[name] = c
	return nil
}

func (r *Registry) Unregister(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.codecs[name]; !ok {
		return false
	}
	delete(r.codecs, name)
	return true
}

func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.codecs[name]
	return c, ok
}

func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.codecs)
}

func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.codecs))
	for name := range r.codecs {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (r *Registry) Encode(name, s string) (string, error) {
	c, ok := r.Lookup(name)
	if !ok {
		return "", ErrNotFound
	}
	return c.Encode(s), nil
}
```

## Walkthrough

`TestNameIsReusableAfterUnregister` is the test that fails for anyone who
implements removal as tombstoning — setting `r.codecs[name] = nil` instead of
deleting. The name still exists as a key, so `Register` sees it and returns
`ErrDuplicate`; `Len` counts it; `Names` lists it. Only `delete` actually frees
the lease.

`TestUnregisterUnknownIsNotAnError` explains the `bool` return. `delete` alone
cannot tell you anything, so the comma-ok read comes first — and it must sit
inside the same `Lock`, or two concurrent `Unregister("tmp")` calls can both
observe the entry and both report `true`.

`Encode` releasing the lock before calling `c.Encode(s)` is not an accident. The
codec is arbitrary user code; running it under `RLock` means any codec that
touches the registry — a fallback lookup, a metrics registration — deadlocks the
process. Resolve under the lock, call outside it.

## Pitfalls

- Tombstoning instead of deleting: the name never becomes free again.
- Checking presence under `RLock` and deleting under `Lock`: a race window between
  the two, and both callers can claim the removal.
- `defer r.mu.Unlock()` *before* the `Lock` call, or forgetting the unlock on the
  duplicate path — the classic way a registry deadlocks under load.
- Taking `Lock` in `Lookup`: correct but serialises the common case; that is what
  `RWMutex` exists to avoid.
- Returning `nil` from `Names` on an empty registry when the contract says empty —
  callers that `range` it are fine, callers that compare are not.
- Ranging the map in `Names` without sorting, so help output and test failures
  differ run to run.
- `Encode` returning `(s, nil)` for an unknown name — a typo in configuration then
  ships unencoded data with no error anywhere.
- Calling the codec while still holding the read lock.
