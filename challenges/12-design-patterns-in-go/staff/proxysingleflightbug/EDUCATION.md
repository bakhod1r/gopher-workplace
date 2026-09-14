# The Leader Nobody Could Find

## Intuition

The leader builds its `call`, arms the `WaitGroup`, releases the lock and goes to
the origin — and never puts the `call` anywhere the next goroutine can see it.
`c.inflight` is written to only by the `delete` in the cleanup block, so it is
empty at every instant. The joiner path

```go
if cl, ok := c.inflight[key]; ok { ... }
```

is unreachable code that reviews right past, because it is *correct* code. It
simply never fires.

That is what makes this bug expensive rather than obvious. Every unit test that
calls `Load` sequentially passes: a second sequential call is a cache hit, and
the in-flight window has already closed. The mechanism only matters in the
window between "I decided to load this" and "the value is in the map", and that
window is exactly where sequential tests never look. It opens for real the first
time a hot key goes cold under production concurrency.

The fix is one line, and its *position* is the whole point. `c.inflight[key] =
cl` must execute while the lock is still held. A goroutine that takes the lock
after the leader releases it must either find the value or find the call — never
neither. Publishing after the unlock would leave a gap in which a second
goroutine sees an empty `entries` and an empty `inflight` and correctly concludes
it should be the leader too, and it would race on the map besides.

## Approach

1. Follow the joiner path back and ask who is supposed to fill `c.inflight`.
2. Nobody is. Publish the call: `c.inflight[key] = cl`.
3. Put it **before** `c.mu.Unlock()`, so the transition from "not present" to
   "in flight" is atomic with respect to every other caller.
4. Everything downstream already holds: the cleanup block stores the value on
   success, deletes the in-flight entry on both paths, and `cl.wg.Done()` releases
   the joiners after `val` and `err` are written.

## Solution

```go
	c.inflight[key] = cl
	c.mu.Unlock()
```

## Walkthrough

`TestStampedeOnOneKey` is the dial. 200 goroutines block on a `start` channel and
are released together onto one cold key. The origin holds a mutex and sleeps 5 ms,
so it serves one caller at a time — the shape of a rate-limited upstream. With the
bug, all 200 become leaders: the origin reports 200 calls, a peak of 200 callers
inside it at once, and the stampede measured **1.12 s** against a 400 ms ceiling.
With the line restored, 199 goroutines find the published call, block on its
`WaitGroup`, and the whole thing finishes in **~10 ms** — a hundredfold margin
under the ceiling, because the wall clock is now one origin call rather than two
hundred queued ones. `Joined()` reads 199 and `Misses()` reads 1.

`TestStampedeAcrossManyKeys` checks that the collapsing is per key and not a
global lock: 400 cold keys, 16 goroutines each, exactly 400 origin calls. Red
produced 6 388.

`TestJoinersShareTheFailure` holds the origin open until all 64 callers have
arrived, then fails. One call, 64 identical `errDown`s, `Len() == 0` — failures
propagate to joiners but are never cached, and the `delete` still runs so the key
is not left permanently in flight.

`TestAReloadIsSingleFlightedAgain` invalidates a warm key and stampedes it again:
the in-flight map has to be usable more than once per key.

`TestHitsAndJoinsAreDistinct` keeps the counters honest — a cached read is a hit,
not a join.

The suite runs under `-race`, which is the other half of "before the unlock": a
publish placed after `c.mu.Unlock()` is an unsynchronised map write and the
detector says so.

## Pitfalls

- **The bug:** the leader never publishes its `call` into `c.inflight`. **The
  fix:** `c.inflight[key] = cl` *before* releasing the lock.
- Publishing after `c.mu.Unlock()`: the check-then-act gap stays open and the map
  write is now a data race — sometimes a hard `fatal error: concurrent map
  writes`, which no `recover` will save you from.
- Calling `c.next.Load(key)` with the mutex held. The stampede disappears because
  everything serialises — and so does every read of every unrelated key. That is
  a global lock wearing a cache's clothes.
- `cl.wg.Add(1)` after the publish: a joiner can take the lock, find the call and
  `Wait` on a counter that is still zero, returning the zero value instantly.
  Arm the WaitGroup before it is reachable.
- Skipping `delete(c.inflight, key)` on the error path: the key keeps a call whose
  leader has finished, and every future request waits on a `WaitGroup` that will
  never be `Done` again.
- `defer cl.wg.Done()` at the top of `Load`: it fires for joiners too, driving the
  counter negative and panicking.
- Counting joiners as misses. `Misses()` should mean "loads started"; if joins
  inflate it, the metric hides exactly the stampede you are trying to detect.
- Assuming single-flight is a cache feature. It is admission control, and it is
  worth having even with no cache at all — anywhere duplicate concurrent work is
  wasted work.
