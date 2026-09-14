# A Singleton With a Test Hook

**Level:** middle  
**Topic:** 06-design-patterns-in-go — singleton

## Context

Feature flags live in one process-wide registry. Tests need to start from a clean
one, and `sync.Once` cannot be un-done — so the singleton needs a `Reset` that is
safe to call while other goroutines are calling `Get`.

## Task

Implement the stub(s) in [singletonreset.go](singletonreset.go):

1. Declare the shared state, then implement `Get`: build with `build()` on first use
   and return the same registry to every caller until a `Reset`.
2. Implement `Reset`: drop the current registry so the next `Get` builds a fresh one.
   It must be safe before anything has been built, safe to call twice, and safe
   concurrently with `Get`.

A registry a caller already holds must keep working after a `Reset` — `Reset` only
changes what later `Get` calls return.

The tests run under `-race` and include concurrent `Get` and `Reset`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Get().Set("beta", true); Get().Enabled("beta")
Output: true      // one shared registry
```

**Example 2:**

```
first := Get(); Reset(); second := Get()
Output: first != second, second.Enabled("beta") == false
```

**Example 3:**

```
held := Get(); held.Set("beta", true); Reset()
Output: held.Enabled("beta") == true, Get().Enabled("beta") == false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | Testability requires a way back to the uninitialised state. |
| 2 | **sync.Once limits** | A `Once` cannot be reset, and copying or reassigning one is a bug — so a resettable singleton uses a mutex. |
| 3 | **Guarding both operations** | `Get` and `Reset` touch the same variable, so both need the same lock. |
| 4 | **Ownership after reset** | Callers keep a pointer; dropping the package's reference does not invalidate theirs. |
| 5 | **Two levels of locking** | The package lock guards *which* registry; the registry's own lock guards its contents. |
| 6 | **Racing a reset** | `Get` must never return nil, however it interleaves with `Reset`. |

## Hint

Whatever `Get` writes, `Reset` clears — under the same lock.

## Validate

```bash
make verify
```
