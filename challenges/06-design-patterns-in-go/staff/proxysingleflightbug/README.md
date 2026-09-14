# The Leader Nobody Could Find

**Level:** staff  
**Topic:** 06-design-patterns-in-go — proxy

## Context

The cache in front of the catalogue has all the machinery for collapsing
duplicate work: a `call` type, an `inflight` map, a joiner path that waits on the
leader's `WaitGroup` and returns its result. The `Joined()` counter has read zero
since the day it was added.

Nobody noticed while traffic was low. Then a hot key was invalidated during peak
and two hundred goroutines missed on the same instant — and every single one of
them went to the origin, which serves one request at a time. What should have
been one round trip became two hundred queued behind each other.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[proxysingleflightbug.go](proxysingleflightbug.go). Find it and fix it.

Required behaviour:

- a cold key is loaded from the subject **exactly once**, however many goroutines
  ask for it at the same moment;
- goroutines that arrive during a load join it and receive the leader's result —
  counted by `Joined()`, not by `Misses()`;
- a failed load is shared with its joiners and cached by nobody;
- the subject is never called with the cache lock held, so a slow load of one key
  never blocks another;
- after the load finishes the key is served from the cache, and a later
  `Invalidate` + stampede is collapsed again.

**Difficulty dial.** `TestStampedeOnOneKey` puts 200 goroutines on one cold key
against an origin that serves one caller at a time and takes 5 ms per call. It
requires exactly one origin call, a peak concurrency of 1 inside the origin, and
the whole stampede to finish **under 400 ms** — every duplicate load is another
5 ms of pure queueing. `TestStampedeAcrossManyKeys` then demands exactly 400
origin calls for 400 cold keys with 16 goroutines racing for each.

The suite runs under `-race`; the fix must introduce no data race.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
200 goroutines Load("cold") at the same instant, origin = 5ms serialised

Want: 1 origin call, ~5ms total, Joined() == 199
Got:  200 origin calls, ~1s total, Joined() == 0
```

**Example 2:**

```
64 goroutines Load("x"); the origin fails

Want: 1 origin call, all 64 receive errDown, Len() == 0
Got:  64 origin calls
```

**Example 3:**

```
Load("a"); Load("a"); Load("a")     // sequential
Output: Misses() == 1, Hits() == 2, Joined() == 0     // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (single-flight proxy)** | The proxy's job under load is not only to remember answers but to ration *questions*. |
| 2 | **Cache stampede / thundering herd** | A cache miss is a synchronisation point: N callers missing at once become N origin calls unless something admits only one. |
| 3 | **Publish before you release the lock** | Anything a later goroutine must find has to be in the shared map *while* the lock is still held; publishing after is publishing never. |
| 4 | **`sync.WaitGroup` as a broadcast** | `Add(1)` before releasing the lock, `Wait` for the result, `Done` once — the joiners' happens-before edge for `val` and `err`. |
| 5 | **Never hold a lock across I/O** | The subject is called with the mutex released, which is what creates the in-flight window this code exists to manage. |
| 6 | **Cleanup on both paths** | `delete(c.inflight, key)` must run whether the load succeeded or failed, or the key is permanently owned by a leader that has gone home. |

## Hint

Read the joiner path, then ask what would have to be true for it to ever run.
Then look at what the leader does with `cl` before it lets go of the lock.

## Validate

```bash
make verify
```
