# The Symbol Cache That Confuses Two Modules

## Intuition

The cached value is "the symbol at this offset *in this module*", but the key is only the offset. With one module loaded that is a bijection and the cache is correct. Add a second module and every offset that exists in both — which is nearly all of them, since every module has code at small offsets — maps to whichever module got there first.

## Approach

1. Notice that `key` drops `m` while the value depends on `m`.
2. The program counter is already globally unique: bases do not overlap, so `pc` identifies both the module and the offset.
3. Key the cache on `pc` and leave the lookup itself, which correctly uses `pc - m.Base`, alone.

## Solution

```go
key := pc
```

## Walkthrough

The fixture loads `app` at base 0x400000 and `runtime` at 0x900000. `Resolve(0x400012)` computes key 0x12, misses, looks up offset 0x12 in `app`, and caches `"app.serve"` under 0x12. `Resolve(0x900012)` computes the same key 0x12, hits, and returns `"app.serve"` — a runtime frame attributed to an application function, with the cache reporting a hit rather than an error.

Keying on `pc` gives 0x400012 and 0x900012 two entries. The scale test walks 100000 interleaved counters over six distinct addresses and checks both the resolved names and that `CacheLen` equals the number of distinct program counters seen — six, not three.

## Pitfalls

- Keying on `m.Name + offset` as a string: correct, but it allocates a string on the hot path of the expensive operation you were trying to memoise.
- Giving each module its own cache map: also correct, and a larger change than the bug — the module lookup still has to run first, so nothing is saved.
- Clearing the cache when a new module loads: it hides the collision until the second module's first frame and reintroduces it immediately afterwards.
