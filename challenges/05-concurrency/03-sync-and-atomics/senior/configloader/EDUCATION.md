# Config Loader

## Intuition

`sync.Once` guarantees exactly one execution of the function you pass it — and that is *all* it guarantees. It cannot know which function you meant. Here both candidates are method values on the same receiver with the same signature, so `once.Do(l.loadDefaults)` type-checks as happily as `once.Do(l.loadFromSource)`.

The failure mode is nasty precisely because the concurrency is flawless: no race, no double fetch, no flake. Every goroutine agrees on a configuration that happens to be the fallback, and the fleet quietly runs with one replica in region "unset".

## Approach

1. Read what the exported documentation promises: fetch from the control plane on first use.
2. Compare it to the function handed to `once.Do`.
3. Pass `l.loadFromSource`, which itself falls back when no source is configured — so the fallback case stays covered.

## Solution

```go
func (l *Loader) Load() Config {
	l.once.Do(l.loadFromSource)
	return l.cfg
}
```

## Walkthrough

- `no_source_uses_fallback` passes either way: with no source, `loadFromSource` installs the same fallback `loadDefaults` would have. A test suite of only that case would ship the bug.
- The three live-config cases fail immediately with the bug — `Load()` returns `{unset 1}` instead of the source's snapshot.
- `TestLoadFetchesOnce` pins the other half of the contract: 32 goroutines, exactly one fetch. It also proves the fix did not degrade to "fetch per call".
- `Fetches()` is incremented inside the `Once` body, so it is written by exactly one goroutine and read after `wg.Wait()` — no synchronisation needed on that field.

## Pitfalls

- Handing `Once.Do` a closure that captures a loop variable or a stale parameter — the same bug with a different disguise.
- Replacing `Once` with a `done bool` flag and a check-then-act: two goroutines then both fetch.
- Calling `once.Do` with a function that returns an error and discarding it: the error is remembered as "done" and never retried, which is `Once`'s intended but frequently unwanted semantics.
- Re-fetching on every call "to be safe", turning a one-shot init into a per-request round trip on the hot path.
