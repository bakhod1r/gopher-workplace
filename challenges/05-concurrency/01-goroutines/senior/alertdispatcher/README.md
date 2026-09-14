# Alert Dispatcher

**Level:** senior
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The alert dispatcher pushes every firing alert to its notification channel. Channel plugins are third-party code and some of them panic on an alert body they did not expect.

The code in [alertdispatcher.go](alertdispatcher.go) compiles, reads plausibly, and is wrong: one malformed alert takes the whole process down. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DispatchAlerts` so that:

1. One goroutine per alert, one error slot each, in input order.
2. A panic inside the work function is converted into that alert's error; the other alert still complete.
3. The error message must say the work panicked.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
DispatchAlerts([]string{"a", "b"}, ok)      => [<nil> <nil>]
```

**Example 2:**

```
DispatchAlerts([]string{"bad"}, f)          => [errFailed]
```

**Example 3:**

```
DispatchAlerts([]string{"boom"}, panicking) => [error containing "panicked"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Panic in a goroutine** | An unrecovered panic anywhere kills the whole process — the parent's `recover` cannot see it. |
| 2 | **`recover` in a deferred function** | `recover` only works when called directly from a deferred function in the panicking goroutine. |
| 3 | **Order of `defer`** | The recovering `defer` and `wg.Done` both run; both must be registered before the risky call. |
| 4 | **Turning a panic into an error** | `fmt.Errorf("...: %v", r)` keeps the incident in the result instead of in a crash. |

## Hint

Which goroutine does `recover` have to run on to catch a given panic?

## Validate

```bash
make verify
go test -race ./...
```
