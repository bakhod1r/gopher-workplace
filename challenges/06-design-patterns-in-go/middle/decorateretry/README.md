# Retry Decorator

**Level:** middle  
**Topic:** 12-design-patterns-in-go — decorator

## Context

Half the outbound calls in the service are worth retrying and half are not — a
`404` will still be a `404` on the third try. Retrying belongs around the operation,
not inside it, and the operation says which failures are worth repeating by wrapping
them in `Permanent`.

## Task

Implement the stub(s) in [decorateretry.go](decorateretry.go):

1. Implement `Retry`, returning a decorated `Op` that attempts the operation up to
   `attempts` times.
2. Return the first success immediately; stop at once on a `Permanent` error and
   return it unchanged; treat `attempts < 1` as `1`.
3. When every attempt fails, return an error matching **both** `ErrGaveUp` and the
   last failure under `errors.Is`.
4. Count actual invocations in `*calls` when it is non-nil.

The decorated `Op` must be reusable — calling it twice runs the retry loop twice.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Retry(failsTwiceThenWorks, 5, &calls)("x")
Output: "x", nil; calls == 3
```

**Example 2:**

```
Input:  Retry(alwaysFails, 3, &calls)("x")
Output: "", err with errors.Is(err, ErrGaveUp) and errors.Is(err, boom); calls == 3
```

**Example 3:**

```
Input:  Retry(returnsPermanent, 5, &calls)("x")
Output: "", the Permanent error itself; calls == 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | Retrying wraps the operation without changing its type, so callers cannot tell a retried op from a plain one. |
| 2 | **Error classification** | The operation decides what is retryable; the decorator only reads that decision. |
| 3 | **errors.Is / errors.As** | Matching through wrappers is what lets the caller ask "did we give up?" and "what failed?" separately. |
| 4 | **Wrapping two errors** | `fmt.Errorf("…: %w: %w", ErrGaveUp, last)` (or `errors.Join`) keeps both matchable. |
| 5 | **Closure state** | The retry counter is per call, not per decoration — a decorated op is reused. |
| 6 | **Defensive parameters** | `attempts < 1` still has to run the operation once; zero attempts would silently do nothing. |

## Hint

`errors.Is` can match two different targets only if both are in the chain.

## Validate

```bash
make verify
```
