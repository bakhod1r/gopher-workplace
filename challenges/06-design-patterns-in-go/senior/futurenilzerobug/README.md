# The Future That Never Arrives

**Level:** senior  
**Topic:** 12-design-patterns-in-go — futures and promises

## Context

`New()` returns a working `Future` and every test that uses it passes. Then a
`Future` is embedded in a job record — `type job struct { ID string; Result Future }` —
because that is the obvious way to attach a pending result to something. The job
is built with a struct literal, as job records always are.

The worker resolves the future. The handler waiting on it never wakes; in another
build, resolving it takes the process down instead. Nothing in either code path
mentions channels.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[futurenilzerobug.go](futurenilzerobug.go). Find it and fix it.

Required behaviour:

- the zero `Future` — `var f Future`, or a `Future` field in a struct literal —
  behaves exactly like one from `New()`;
- `Get` blocks until resolution and then returns the pair, repeatably;
- `Wait` returns a non-nil channel that is closed on resolution, and every call
  hands out the **same** channel;
- `Resolve` settles once and wakes every waiter, whatever the future was built
  with.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
var f Future; f.Resolve("ok", nil); f.Get()
Output: "ok", nil
```

**Example 2:**

```
j := &job{ID: "j-1"}          // j.Result is a zero Future
go j.Result.Resolve("done", nil)
j.Result.Get()
Output: "done", nil
```

**Example 3:**

```
var f Future; first, second := f.Wait(), f.Wait(); f.Resolve("ok", nil)
Output: both channels close
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Useful zero values** | Go's convention is that a type's zero value works (`sync.Mutex`, `bytes.Buffer`). A type that needs a constructor must either enforce it or survive without it. |
| 2 | **Nil channels** | A receive on a nil channel blocks forever, and a `close` of one panics. Neither is an error the compiler will mention. |
| 3 | **Lazy initialisation** | The fix is to create the channel on first use, under the lock that already exists — not to demand a constructor. |
| 4 | **One channel, every path** | `Get`, `Wait` and `Resolve` must agree on which channel is *the* channel, or waiters wait on one that is never closed. |
| 5 | **Locked helpers** | A `…Locked` method documents that the caller holds the mutex; that is what makes a lazy init safe here. |
| 6 | **Deadlock vs panic** | The same nil channel gives a silent hang on the read side and a crash on the write side — one bug, two unrelated-looking incident reports. |
| 7 | **Testing for hangs** | Never call a possibly-blocking API directly in a test; run it in a goroutine and race it against a timer, or one bug takes the whole suite hostage. |

## Hint

`New` makes the channel. Ask what makes it for a `Future` that never went through
`New`.

## Validate

```bash
make verify
```
