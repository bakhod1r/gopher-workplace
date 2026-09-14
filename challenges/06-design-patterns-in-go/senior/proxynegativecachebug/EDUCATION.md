# The Outage That Never Ended

## Intuition

Two statements in the wrong order:

```go
c.entries[key] = &entry{val: v}
if err != nil {
	return "", err
}
```

The store runs unconditionally. When the subject fails it returns `("", err)`, so
the line above writes `&entry{val: ""}` into the map and *then* reports the error
to the caller. The caller sees a proper failure and retries — and the retry is a
cache **hit**, because the key is now present. It returns `"", nil`: empty, and
confidently so.

That is the worst shape a cache bug can take. A stale value is at least a value
the origin once produced. This one fabricates an answer out of a failure and
strips off the only evidence that anything went wrong. Nothing expires it,
because the cache has no TTL; nothing corrects it, because from the cache's point
of view the key loaded fine.

An error is a statement about the *call*, not about the *key*. "The origin
refused the connection" is a fact about the last two milliseconds of the network.
Filing it under `key` promotes a transient condition to a permanent one.

## Approach

1. Notice that the store is unconditional and the error check comes after it.
2. Return the error first; reach the store only on the success path.
3. Do not reach for `if v != ""` — the value is irrelevant. The `err` is the
   thing that decides whether there is anything to remember.

## Solution

```go
	if err != nil {
		return "", err
	}
	c.entries[key] = &entry{val: v}
```

## Walkthrough

`TestFailureIsNotCached` calls `Load("x")` three times against a subject that is
down. With the bug, the first call stores `{val: ""}` and returns `errDown`; the
second finds the entry and returns `"", nil`, and the assertion fires naming the
value the cache invented. Fixed, all three calls miss, all three reach the
subject, all three return `errDown`, and `Len()` stays 0.

`TestRecoveryAfterAnOutage` is the production story compressed: one failed load,
the origin comes back, and the next `Load` must produce `"x-v2"`. Under the bug
it produces `""` forever — the origin is never consulted again.

`TestEmptyValueIsCached` is the guard against over-correcting. A subject that
genuinely returns `("", nil)` must be cached exactly once. A "fix" that skips the
store when `v == ""` passes the failure tests and fails this one.

`TestAtScale` shows the blast radius: 20 000 keys requested during an outage,
`Len()` must be 0 afterwards, and every key must serve the origin's real value on
recovery. Under the bug the cache emerges from the outage holding 20 000 poisoned
entries and the failure count in the message is the size of the outage.

## Pitfalls

- **The bug:** storing the entry before checking `err`. **The fix:** return on
  error first; the store belongs on the success path only.
- "Fixing" it with `if v != ""` — that refuses to cache a legitimately empty
  value and still caches a failure whose subject happened to return a partial
  string alongside the error.
- Caching the error itself (`entry{val: v, err: err}`) and returning it on a hit:
  now the failure is sticky *and* honest, which is a different bug. Deliberate
  negative caching needs its own short TTL and an explicit policy.
- `delete(c.entries, key)` on failure instead of simply not writing: harmless
  here, but it silently evicts a *good* entry cached earlier just because one
  later refresh failed.
- Returning `v` rather than `""` on the error path — callers who ignore the error
  (and some always will) then act on a partial read.
- Assuming the second return of a map index is the only way a key can be
  "present"; an entry holding a zero value is present, and `ok` cannot tell you
  how it got there.
- Counting a failed load as a hit or forgetting to count it as a miss: the hit
  rate then looks excellent precisely while the origin is down, which is when you
  most need the metric to be honest.
