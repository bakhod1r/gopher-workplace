# Session Registry

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Every authenticated request touches the in-memory session store: look the session up, bump its hit counter, hand it back. Expired cookies are ordinary traffic — a public endpoint sees them constantly — so the "not found" path runs as often as the happy path.

The code in [sessionregistry.go](sessionregistry.go) compiles and passes a single-threaded happy-path smoke test, and then the first expired cookie takes the whole service down. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Touch` so that:

1. A hit increments `Hits` and returns the session with `true`.
2. A miss returns `nil, false`.
3. **Every** path out of `Touch` releases the mutex, so later calls still work.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Add(&Session{ID: "s1"}); r.Touch("s1")   => &Session{ID:"s1", Hits:1}, true
```

**Example 2:**

```
r.Touch("missing")                          => nil, false
```

**Example 3:**

```
r.Touch("missing"); r.Len()                 => 1   // registry still usable
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every exit path unlocks** | A lock is released on the paths you forgot, not the ones you tested. |
| 2 | **`defer mu.Unlock()`** | Registering the unlock next to the lock makes the number of paths irrelevant. |
| 3 | **Deadlock symptoms** | The victim is the *next* caller, not the one that leaked the lock — the stack trace blames the innocent. |
| 4 | **Bounded waits in tests** | A test for a deadlock must fail, not hang; run the call in a goroutine and select on a timer. |

## Hint

Count the `return` statements in the function, then count the `Unlock` calls.

## Validate

```bash
make verify
go test -race ./...
```
