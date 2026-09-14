# Initialisation That May Fail

**Level:** middle  
**Topic:** 12-design-patterns-in-go — singleton

## Context

The pool cannot be opened at start-up: the DSN arrives from a config service that may
not be ready yet. `sync.Once` is the wrong tool here — it would record the failed
attempt as "done" and every later caller would get a nil pool with no way to retry.

## Task

Implement the stub(s) in [singletonerrinit.go](singletonerrinit.go):

1. Implement `Get`: open the pool on first use, return `(nil, err)` when `open`
   fails, and **retry** on the next call. Once it has succeeded, return the same pool
   forever without calling the opener again.
2. Implement `Reset`, which drops the instance so the next `Get` opens a new one.

`Get` is called from many goroutines: exactly one successful open, and no caller
sees a partially initialised singleton.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
SetDSN(""); Get()
Output: nil, ErrNoDSN; Attempts() == 1
```

**Example 2:**

```
SetDSN("postgres://x"); Get()
Output: a pool, nil; Attempts() == 2      // the failure did not stick
```

**Example 3:**

```
Get(); SetDSN("changed"); Get()
Output: the same pool both times; Attempts() unchanged
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | Lazy initialisation and *fallible* initialisation are different problems with different tools. |
| 2 | **sync.Once limits** | `Do` marks the call done whether or not it succeeded, and a `Once` cannot be reset — so it cannot express "retry". |
| 3 | **Mutex-guarded lazy init** | Lock, check, build, assign, unlock: the straightforward retryable form. |
| 4 | **Critical section scope** | Holding the lock across the open serialises concurrent callers, which is what prevents two opens. |
| 5 | **Test seams** | `Reset` exists for tests; it must take the same lock as `Get`. |
| 6 | **Error propagation** | A failed init returns the error to *this* caller, leaving the singleton uninitialised for the next one. |

## Hint

The lock has to be held while the opener runs, or two goroutines both find nil.

## Validate

```bash
make verify
```
