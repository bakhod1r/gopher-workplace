# API Key Revocation Set

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every authenticated request asks the same question: has this API key been pulled? In a healthy fleet the answer is "no" for weeks on end, because the revocation set is empty. Taking a read lock a hundred thousand times a second to look in an empty map is real, measurable waste — `RLock` still writes to a shared cache line, and readers contend with each other on it.

So the set gets a tripwire: an `atomic.Bool` that is false until the first revocation ever happens. While it is false, `IsRevoked` returns without touching the mutex. Once an operator pulls a key, the tripwire flips forever and readers fall back to the read lock. Fast path, slow path, and the correctness argument for why the fast path is safe.

## Task

Implement the exported function(s) in [apikeyrevoker.go](apikeyrevoker.go) so that:

1. `NewRevoker` returns a Revoker with an initialised map.
2. `Revoke` rejects an empty id, takes the **write** lock, reports `false` if the key is already in the map, otherwise records the tick, bumps `count`, and stores `true` into the tripwire.
3. `IsRevoked` returns `false` immediately when the tripwire is false; otherwise it takes the **read** lock and looks the key up.
4. `RevokedAt` does the same and returns the recorded tick.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  r := NewRevoker(); r.Revoke("k1", 7); r.IsRevoked("k1")
Output: true
```

**Example 2:**

```
Input:  r := NewRevoker(); r.Revoke("k1", 7); r.Revoke("k1", 9); r.RevokedAt("k1")
Output: 7, true   // the second revoke changed nothing
```

**Example 3:**

```
Input:  NewRevoker().IsRevoked("k1")
Output: false   // answered without taking any lock
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.RWMutex** | Many concurrent `RLock` holders, or one `Lock` holder — never both. |
| 2 | **Atomic fast path** | A one-word atomic can answer the common case before the lock is ever touched. |
| 3 | **Safe fast paths only** | The tripwire may only ever go false→true, and a stale `false` must be harmless. |
| 4 | **Write-once semantics** | "Did *I* revoke it?" needs the check and the insert inside one write lock. |
| 5 | **atomic.Int64 counters** | `count` is read without a lock, so it cannot be a plain `int`. |

## Hint

Order matters inside `Revoke`: insert into the map first, then `any.Store(true)`. Do it the other way round and a reader can see the tripwire flip, take the read lock, and find nothing — harmless here, but the habit of publishing the flag last is what keeps such fast paths correct.

## Validate

```bash
make verify
go test -race ./...
```
