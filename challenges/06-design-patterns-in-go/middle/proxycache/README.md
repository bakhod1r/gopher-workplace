# Caching Proxy

**Level:** middle  
**Topic:** 12-design-patterns-in-go — proxy

## Context

The catalogue loader hits the network and takes tens of milliseconds; the same
handful of keys is requested thousands of times a minute. We do not want callers
to learn about caching, so we put a proxy in front of the loader that satisfies
the very same `Loader` interface: the first request for a key pays the cost, the
rest are answered from memory.

## Task

Implement the stub(s) in [proxycache.go](proxycache.go):

1. Give `Cache` its fields and implement `NewCache`.
2. Implement `Load` — a **miss** consults the subject and remembers a successful
   result; a **hit** answers from memory without touching the subject.
3. A failed load is returned to the caller and **not** remembered: the next call
   for that key must reach the subject again.
4. Implement `Hits`, `Misses`, and `Invalidate` (invalidating an unknown key does
   nothing).

Efficiency is graded: the hit path must be a lookup, not a rebuild — it must
perform **zero allocations per call** (`testing.AllocsPerRun`). An empty string is
a real cached value, not an absent entry.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  c.Load("a"); c.Load("a")
Output: "v:a", nil both times — subject called once, Hits()=1, Misses()=1
```

**Example 2:**

```
Input:  subject always fails; c.Load("a"); c.Load("a")
Output: errBoom twice — subject called twice, Hits()=0, Misses()=2
```

_Explanation:_ caching a failure would pin a transient outage in memory forever.

**Example 3:**

```
Input:  c.Load("a"); c.Invalidate("a"); c.Load("a")
Output: subject called twice
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (caching proxy)** | Same interface as the subject, so caching is a deployment decision, not an API change. |
| 2 | **Maps: comma-ok** | `v, ok := m[k]` distinguishes "cached empty string" from "not cached"; `v != ""` does not. |
| 3 | **Error handling** | Only the success path writes to the cache; the error is passed through untouched. |
| 4 | **`errors.Is`** | Callers compare against the subject's sentinel, so the proxy must not rewrap or swallow it. |
| 5 | **Allocation cost** | A hit that builds a struct, formats a key, or copies a map allocates — a plain map read does not. |
| 6 | **Cache invalidation** | `delete` on a missing key is a no-op, so `Invalidate` needs no existence check. |

## Hint

The whole method is one comma-ok lookup and two counters. Ask yourself which of
the two things the subject returned is allowed into the map.

## Validate

```bash
make verify
```
