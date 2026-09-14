# Unwinding The Stack

**Level:** middle  
**Topic:** 06-design-patterns-in-go — facade

## Context

Start-up opens resources on top of each other: config, then the database that
needs it, then the cache that sits on the database. Shutdown has to run the film
backwards — and it has to finish. The old version closed forward and stopped at
the first error, which left sockets open every time a flush failed.

## Task

Implement the stub(s) in [facadeshutdown.go](facadeshutdown.go):

Implement `Stack.Close`, which

1. closes every registered resource in the **reverse** of push order;
2. keeps going after a failure — every remaining resource is still closed;
3. wraps each failure as `facadeshutdown: <name>: <error>` and returns all of
   them through `errors.Join`, so `errors.Is` finds any of them;
4. leaves the stack empty, so a second `Close` closes nothing and returns `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  push config, db, cache; Close()
Output: closes cache, db, config; returns nil
```

**Example 2:**

```
Input:  push config, db(fails), cache; Close()
Output: still closes cache, db, config; err wraps the db failure
```

**Example 3:**

```
Input:  push db; Close(); Len(); Close()
Output: 0, then nil      // shutdown is idempotent
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | The facade owns the lifecycle of its subsystems, which means it owns their teardown order too. |
| 2 | **LIFO teardown** | Reverse order is what keeps every resource alive until the things built on it are gone. |
| 3 | **errors.Join** | Shutdown has no "first failure" to report — every resource still gets closed, so every error still matters. |
| 4 | **Error wrapping** | `%w` inside each joined error keeps `errors.Is` working through the join. |
| 5 | **Idempotence** | Clearing the slice makes a second `Close` a no-op, which matters when both `defer` and an explicit path call it. |
| 6 | **Reverse iteration** | `for i := len(s.resources) - 1; i >= 0; i--`, or `slices.Backward` for the range form. |

## Hint

Two things have to be true even when a close fails: the loop continues, and the
error is kept for later.

## Validate

```bash
make verify
```
