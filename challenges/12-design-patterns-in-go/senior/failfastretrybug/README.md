# Retrying the Unretryable

**Level:** senior  
**Topic:** 12-design-patterns-in-go — fail fast

## Context

The retry helper was added for flaky upstreams and it does that job well. Then
billing rotated a credential.

Every request now fails with "bad credentials" — five times each, with backoff.
The upstream's lockout counter fires within a minute, the audit log fills with
identical rejections, the retries turn a 200ms failure into a 2-second one, and
the outage lasts as long as the retries do. Nothing here is a network problem, and
no amount of waiting will make a rejected credential correct.

The marker for this already exists: `Permanent`. `Retry` never asks.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[failfastretrybug.go](failfastretrybug.go). Find it and fix it.

Required behaviour of `Retry`:

- a permanent failure ends it on the attempt that produced it — no further calls,
  no sleeping, and the error returned **as-is** (not wrapped in `ErrExhausted`);
- the marker is recognised through wrapping (`fmt.Errorf("...: %w", …)`);
- transient failures keep their current behaviour: retry up to `MaxAttempts`,
  sleeping `Backoff` between attempts, then return the last error joined with
  `ErrExhausted`;
- success returns immediately, with no sleep after the successful attempt.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
Retry(policy(5), func(int) error { return Permanent(errAuth) })
Output: Result{Attempts: 1}, errAuth — no sleeping, no ErrExhausted
```

**Example 2:**

```
// fails transiently twice, then refuses permanently
Retry(policy(6), op)
Output: Result{Attempts: 3}, errAuth
```

**Example 3:**

```
Retry(policy(4), func(int) error { return errTimeout })
Output: Result{Attempts: 4}, ErrExhausted (errTimeout still reachable)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fail fast** | Retrying is only correct when the failure might not recur. A refusal repeats by definition. |
| 2 | **Error classification** | Retry logic needs a *taxonomy*, not a boolean per call site: transient versus permanent has to be carried by the error itself. |
| 3 | **`errors.As` with a marker type** | A wrapper type plus `Unwrap` lets the classification survive every layer that adds context. |
| 4 | **Never classify by message text** | `strings.Contains(err.Error(), …)` breaks on the first reworded message and on a transient error that happens to mention the word. |
| 5 | **Retry amplification** | N retries multiply load, audit noise and lockout counters at exactly the moment the dependency is unhappy. |
| 6 | **Distinguishable outcomes** | "Gave up after N" and "was refused" need different errors; only one of them is worth alerting on. |
| 7 | **Injected sleep** | `Policy.Sleep` makes backoff observable and instant in tests — and lets a test assert that nothing slept at all. |

## Hint

The loop reacts to `last == nil` and to nothing else about `last`.

## Validate

```bash
make verify
```
