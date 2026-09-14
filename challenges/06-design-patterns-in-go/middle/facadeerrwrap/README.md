# Naming The Subsystem That Failed

**Level:** middle  
**Topic:** 06-design-patterns-in-go — facade

## Context

The order pipeline drives three subsystems behind one `Run` call. When one of
them fails, the caller sees `connection refused` — and has no idea which of the
three refused it. On-call spends the first ten minutes of every incident working
out where the error came from. The facade knows; it just has to say so.

## Task

Implement the stub(s) in [facadeerrwrap.go](facadeerrwrap.go):

1. Implement `Run`, which drives the subsystems in order with the same job.
   The first failure aborts the run and is returned wrapped as
   `facadeerrwrap: <name>: <subsystem error>` — with the original error still
   reachable through `errors.Is` and `errors.As`. No later subsystem runs.
2. Implement `Names`, which lists the subsystem names in run order.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewPipeline(inventory, payment).Run("order-1")     // both succeed
Output: nil
```

**Example 2:**

```
Input:  NewPipeline(inventory, payment).Run("order-1")     // payment returns errDeclined
Output: error with message "facadeerrwrap: payment: card declined",
        errors.Is(err, errDeclined) == true
```

**Example 3:**

```
Input:  NewPipeline(inventory, payment, shipping).Run("order-1")   // payment fails
Output: shipping is never called
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | The facade is the only layer that knows which subsystem produced a given error, so it is the only one that can label it. |
| 2 | **Error wrapping** | `fmt.Errorf("%s: %w", name, err)` adds context and keeps the cause; `%v` would discard it. |
| 3 | **errors.Is / errors.As** | Both walk the `Unwrap` chain, so callers can still match sentinels and error types through the facade. |
| 4 | **Fail fast** | Stopping at the first failure keeps the reported cause unambiguous. |
| 5 | **Interfaces** | `Subsystem` lets the facade drive components it did not write; the tests supply their own. |
| 6 | **Slice preallocation** | `Names` knows its length up front, so `make([]string, 0, len(p.subs))` avoids regrowth. |

## Hint

The difference between a debuggable pipeline and an opaque one is the verb `%w`.

## Validate

```bash
make verify
```
