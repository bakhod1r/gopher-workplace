# Webhook Fanout

**Level:** senior
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The webhook fanout delivers one event to every subscribed hook. Subscriber payload templates are user-supplied, so a malformed one can panic inside the renderer.

The code in [webhookfanout.go](webhookfanout.go) compiles, reads plausibly, and is wrong: one malformed hook takes the whole process down. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FanoutWebhooks` so that:

1. One goroutine per hook, one error slot each, in input order.
2. A panic inside the work function is converted into that hook's error; the other hook still complete.
3. The error message must say the work panicked.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
FanoutWebhooks([]string{"a", "b"}, ok)      => [<nil> <nil>]
```

**Example 2:**

```
FanoutWebhooks([]string{"bad"}, f)          => [errFailed]
```

**Example 3:**

```
FanoutWebhooks([]string{"boom"}, panicking) => [error containing "panicked"]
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
