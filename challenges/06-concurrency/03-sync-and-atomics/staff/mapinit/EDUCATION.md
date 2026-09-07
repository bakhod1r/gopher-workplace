# Map Init

## Intuition

`sync.Map` makes each individual operation atomic. It does not make a *sequence* of them atomic, and `Load` … `build` … `Store` is a sequence with a wide gap in the middle — the whole handshake. Every caller that arrives while the first one is inside `build` sees an empty slot, builds its own connection, and stores it over the previous one. The last writer wins, and every earlier caller walks away holding a connection nobody else knows about, which stays open upstream.

`LoadOrStore` collapses the check and the publish into one atomic step, so exactly one caller wins. But storing the *finished* value still means every caller had to build one to have something to offer. The trick is to make the thing being stored cheap: an empty per-key entry. The winner of `LoadOrStore` and all the losers then share that entry, and a `sync.Once` inside it means one of them performs the handshake while the rest block until the result is ready.

## Approach

1. `LoadOrStore` a fresh, empty entry for the region — cheap, so racing on it costs nothing.
2. Whichever entry comes back is the shared one; everybody uses it.
3. Do the expensive build inside `entry.once.Do`, which the losers wait on.

## Solution

```go
type entry struct {
	once sync.Once
	conn *Conn
}

v, _ := r.conns.LoadOrStore(region, &entry{})
e := v.(*entry)
e.once.Do(func() { e.conn = build() })
return e.conn
```

## Walkthrough

- `TestGetIsStableForOneCaller` passes with the bug: with no overlap, `Load`/`Store` behaves exactly like `LoadOrStore`.
- The builder deliberately calls `runtime.Gosched()` so the window between the check and the store is wide, making the race reliable rather than occasional.
- `TestConcurrentFirstUseBuildsOnce` asserts both halves of the contract — identity (every caller got the same pointer) and cost (exactly one handshake).
- `TestManyRegionsUnderLoad` runs 6_400 callers across 200 regions, which also catches a "fix" that serialises everything behind a single global lock; the per-key entry keeps regions independent.
- `sync.Once` gives the losers a happens-before edge on `e.conn`, so reading it after `Do` returns is race-free — `go test -race` confirms it.

## Pitfalls

- `Load`-then-`Store` around expensive initialisation — the defect here; it is a check-then-act race with a very wide window.
- `LoadOrStore(region, build())`: builds unconditionally on every call, even for a region that already exists.
- Building first and discarding the loser's connection: better, but the handshake was still paid *n* times, and the discarded socket must then be closed explicitly.
- Guarding the whole registry with one mutex held across `build`: correct, and one slow region's handshake then blocks every other region.
