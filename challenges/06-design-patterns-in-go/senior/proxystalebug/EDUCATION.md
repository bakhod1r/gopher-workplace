# The Entry That Never Expires

## Intuition

The hit path does one thing too many:

```go
e.expiresAt = now.Add(c.ttl)
```

That line turns an absolute TTL into a *sliding* one. The entry no longer expires
`ttl` after the load that created it; it expires `ttl` after the last read. For a
key nobody touches, the two policies look identical — which is why the bug
survived review. For a key read more often than once per `ttl`, the deadline is
pushed forward on every single read and never arrives.

The pointer in `map[string]*entry` is what makes it possible: the hit path holds
the very entry the cache stores, so an innocent-looking assignment mutates cache
state from a read.

The two policies answer different questions. Absolute TTL bounds **staleness**:
"no answer is more than 100 ms out of date". Sliding expiry bounds **idleness**:
"drop what nobody has asked for in 100 ms" — an eviction policy, not a freshness
one. This cache promises the first and implements the second.

## Approach

1. Recognise the hit path as read-only.
2. Delete the renewal assignment; the entry keeps the `expiresAt` its load gave it.
3. Everything else already holds: the miss path stamps `now.Add(c.ttl)` at load
   time, so a reload naturally starts a fresh window.

## Solution

```go
	if e, ok := c.entries[key]; ok && now.Before(e.expiresAt) {
		c.hits++
		return e.val, nil
	}
```

## Walkthrough

`TestAHotKeyStillExpires` loads `"a"` at `t=0`, stamping `expiresAt = 100ms`. It
then reads at 10, 20, … 90 ms — nine hits. With the bug, the read at 90 ms rewrote
`expiresAt` to 190 ms, so the check at 110 ms still found the entry live and
returned the original `"a-v1"`. Without the assignment, `expiresAt` is still
100 ms at `t=110ms`, `now.Before(e.expiresAt)` is false, the code falls through to
the miss path, and the origin returns `"a-v2"`.

`TestAtScale` shows the production shape of it. 20 000 keys are loaded at `t=0`
and then read five more times inside the window — `calls` must stay at exactly
20 000. Time then jumps a full `ttl` past every entry, and each key must reload:
`calls` must reach 40 000. Under the bug, the last read inside the window renewed
every entry, so the pass after the jump is still inside the renewed windows and
`calls` stays at 20 000 — the message reports how many keys kept themselves alive.

`TestReloadRestartsTheWindow` guards the fix from over-correction: expiry is not
"one window per key forever", it restarts each time the value is genuinely
reloaded.

## Pitfalls

- **The bug:** renewing `expiresAt` on a cache hit. **The fix:** delete that line;
  the hit path must not write.
- "Fixing" it by storing `entry` by value instead of `*entry`: the assignment then
  mutates a copy, the symptom disappears, and the read path still pretends to
  update state that nobody can see.
- Renewing only "sometimes" (every Nth hit, or when close to expiry): staleness is
  still unbounded, just harder to reproduce.
- Swapping `now.Before(e.expiresAt)` for `!e.expiresAt.Before(now)`, which flips
  the boundary case and serves an entry exactly at its expiry instant.
- Storing an age (`loadedAt`) but comparing it against the *read* time rather than
  the load time — the same bug wearing different field names.
- Sweeping the whole map for expired entries on each `Load` to "keep it tidy":
  correct, but it makes every lookup O(n) and the scale test crawls.
- Using `time.Now()` directly instead of the injected clock, which makes expiry
  untestable without sleeping.
