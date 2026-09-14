# API Key Revocation Set

## Intuition

An `RWMutex` is the right tool when reads dominate writes — but "free" it is not. `RLock` and `RUnlock` both write to the mutex's internal reader counter, so a hundred thousand readers a second are all bouncing one cache line between cores, to look inside a map that is almost always empty.

The fix is a *tripwire*: one atomic word that summarises the whole structure. "Has anything ever been revoked?" If no, the answer to every `IsRevoked` is `false` and no lock is needed. If yes, fall through to the real data structure. This pattern only works when the summary is monotonic — false→true, never back — and when a momentarily stale read of it is harmless.

## Approach

1. `NewRevoker`: `&Revoker{revoked: make(map[string]int64)}`. The atomics zero-value correctly.
2. `Revoke`: reject `""` up front. `Lock`/`defer Unlock`. If the key is already present, return `false` unchanged. Otherwise store the tick, `count.Add(1)`, `any.Store(true)`, return `true`.
3. `IsRevoked`: `if !r.any.Load() { return false }`, then `RLock`/`defer RUnlock` and a map lookup.
4. `RevokedAt`: identical shape, returning the tick alongside the found flag.

## Solution

```go
func NewRevoker() *Revoker {
	return &Revoker{revoked: make(map[string]int64)}
}

func (r *Revoker) Revoke(keyID string, atTick int64) bool {
	if keyID == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.revoked[keyID]; ok {
		return false
	}
	r.revoked[keyID] = atTick
	r.count.Add(1)
	r.any.Store(true)
	return true
}

func (r *Revoker) IsRevoked(keyID string) bool {
	if !r.any.Load() {
		return false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.revoked[keyID]
	return ok
}

func (r *Revoker) RevokedAt(keyID string) (int64, bool) {
	if !r.any.Load() {
		return 0, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	tick, ok := r.revoked[keyID]
	return tick, ok
}
```

## Walkthrough

Forty-eight operators race to revoke the same key, each passing its own index as the tick:

- All forty-eight queue on `Lock`. The first in finds the map empty, writes `revoked["shared-key"] = i`, and returns `true`.
- The other forty-seven each find the key present and return `false` *without* overwriting the tick. `Count()` is 1, and `RevokedAt` returns the winner's tick — the test checks precisely that pairing, which is only possible if the check and the insert happened under one lock.

Meanwhile in the readers/writers test, twenty-four readers spin on `IsRevoked` while eight writers revoke. A reader that runs before the first revocation returns from the tripwire. A reader that runs after it takes `RLock`, which blocks only while some writer holds the write lock — and never blocks another reader.

Why is the stale-tripwire read safe? Because the only transition is false→true. A reader that misses the flip reports "not revoked" for a key that was revoked microseconds ago — the same answer it would have given had it arrived a moment earlier. It can never report a *revoked* key as valid forever, and it can never report a valid key as revoked.

## Pitfalls

- **Reading `len(r.revoked)` instead of an atomic tripwire** to decide whether to lock. Reading a map without the lock while a writer inserts is a data race, and `-race` fails immediately.
- **`any.Store(true)` before inserting into the map**, then relying on the flag to mean "the map is populated". Publish the summary *after* the data.
- **Making `count` a plain `int` field.** `Count()` reads it with no lock, so it must be `atomic.Int64`.
- **Using `Lock` in `IsRevoked`.** It compiles and is correct, but it serialises every reader — throwing away the only reason to reach for an `RWMutex`.
- **Upgrading `RLock` to `Lock`** by unlocking and relocking mid-function, assuming the state did not change. It did; re-check after you take the write lock.
- **Letting the tripwire go back to false** if a future `Unrevoke` is added. The moment the summary is non-monotonic, the whole fast path becomes unsound.
