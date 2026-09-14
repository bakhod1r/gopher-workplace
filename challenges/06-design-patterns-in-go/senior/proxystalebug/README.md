# The Entry That Never Expires

**Level:** senior  
**Topic:** 12-design-patterns-in-go — proxy

## Context

The catalogue proxy caches each key for 100 ms. Cold keys refresh exactly as
designed. The keys everyone actually reads — the front-page ones, hit hundreds of
times a second — serve the same value for hours after the origin changed it. The
busier a key is, the more stale it gets, which is precisely backwards.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[proxystalebug.go](proxystalebug.go). Find it and fix it.

Required behaviour:

- an entry is valid for `ttl` measured from **the load that produced it**;
- reading an entry, however often, does not extend its life;
- past its expiry the entry is reloaded from the subject, and the fresh load
  starts a new window;
- failures are never cached, and keys expire independently.

This is graded at scale too: `TestAtScale` drives 20 000 hot keys through a full
window — each read many times inside it — and requires every single one to reload
once the window closes. Lookup must stay O(1) per key; no sweeping the map on
each call.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
t=0    Load("a")   -> origin, "a-v1"
t=50ms Load("a")   -> cached, "a-v1"
t=110ms Load("a")

Want: "a-v2"      // the entry died at t=100ms
Got:  "a-v1"      // the read at t=50ms pushed expiry out to t=150ms
```

**Example 2:**

```
a key read every 10ms forever, ttl=100ms

Want: a reload every 100ms
Got:  the origin is never consulted again
```

**Example 3:**

```
t=0 Load("a"); t=100ms Load("a"); t=150ms Load("a")
Output: "a-v1", "a-v2", "a-v2"      // already correct: a reload restarts the window
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (caching proxy)** | The proxy's freshness policy is invisible to callers, so a wrong policy is invisible too. |
| 2 | **TTL vs idle timeout** | Absolute expiry bounds *staleness*; sliding expiry bounds *idleness*. They are different products. |
| 3 | **Pointer values in maps** | `map[string]*entry` hands out a shared, mutable entry — the read path can rewrite cache state by accident. |
| 4 | **`time.Time` comparison** | `Before` is strict, so `now == expiresAt` is already expired; the boundary is part of the contract. |
| 5 | **Injected clocks** | Taking `now func() time.Time` makes expiry deterministically testable instead of `time.Sleep`-flaky. |
| 6 | **Staleness at scale** | With 20k hot keys, a policy that renews on read means the origin is never consulted again — a cache that has silently become a fork of the data. |

## Hint

Count how many statements in the hit path have any business being there. Reading
a cache should not write to it.

## Validate

```bash
make verify
```
