# The Snapshot That Wasn't

## The bug

`Snapshot` allocates a new map and then fills it with the registry's own
pointers:

```go
out := make(map[string]*Backend, len(r.backends))
for name, b := range r.backends {
	out[name] = b       // same *Backend the registry holds
}
```

The map is a copy; the backends are not. `snap["us"].Weight = 99` dereferences a
pointer the registry is still using, so the write lands in the live registry —
without the lock, from a goroutine that believed it was only reading.

## Why it looks correct

Every instinct that usually catches this is satisfied. There *is* a fresh
allocation. The lock *is* held. `delete(snap, "eu")` really does leave the
registry alone, so the first thing anyone tests passes. `Lookup` and `Register`
already copy their values, which makes the codebase look consistently defensive.

The remaining gap is only visible if you ask what the map's *values* are. A
`map[string]*Backend` copy duplicates the keys and the pointers — one level. The
pointed-at structs are shared, and a pointer in a return value is a standing
permission to mutate.

## The fix

Copy the value, not the pointer:

```go
func (r *Registry) Snapshot() map[string]*Backend {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]*Backend, len(r.backends))
	for name, b := range r.backends {
		copied := *b
		out[name] = &copied
	}
	return out
}
```

`copied := *b` dereferences under the read lock and produces a `Backend` the
registry has never seen; `&copied` is a pointer only the caller holds. `Backend`
contains no reference fields, so one level of copying is genuinely deep here — add
a `[]string` or a `map[string]string` field later and this function needs another
look.

## Walkthrough

`TestWhatIfCalculationOnASnapshot` is the production incident in miniature. The
admin page flips `snap["ap"].Enabled = true` to total up a hypothetical, and with
the bug that write goes straight into the registry: `r.Enabled()` then reports
`[ap eu us]` and real traffic starts hitting a backend that was deliberately off.
With the fix it still reports `[eu us]`.

`TestSnapshotsAreIndependentOfEachOther` catches the same bug from a different
side: with shared pointers, two snapshots are two views of one set of structs, so
editing the first changes the second. Independent copies make them genuinely
separate.

`TestSnapshotAfterRegistrySeesNewEntries` pins the other half of the contract, and
guards against an over-correction — caching one snapshot and returning it forever
would pass every isolation test and fail this one.

## Pitfalls

- `maps.Clone(r.backends)`: also a shallow copy, and it looks even more like
  "obviously correct".
- Copying only the fields the caller "should" touch — the next field added is
  shared again.
- Returning `map[string]Backend` to dodge the problem: the right design, but it
  changes the signature, which this task forbids.
- Dereferencing outside the lock (building the list of pointers first, copying
  after `RUnlock`) — that reintroduces a genuine data race.
- Caching the snapshot to "save allocations", which breaks the see-later-changes
  half of the contract.
- Assuming `RLock` protects the returned data. It protects the read; ownership of
  what leaves the function is a separate question, and one the type system will
  not ask for you.
