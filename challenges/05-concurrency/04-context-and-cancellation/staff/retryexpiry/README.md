# Retry Expiry

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Retrying a transient failure is only worth it while somebody is still waiting for the answer. Once the caller has gone — cancelled, timed out, hung up — every further attempt is load the backend receives *during an incident*, on behalf of a client that has already given up and, very likely, retried through the load balancer.

The code in [retryexpiry.go](retryexpiry.go) compiles, retries transient failures and stops on permanent ones. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Do` so that:

1. Success ends the retries, and a permanent error is not retried.
2. Exhausted attempts report the last transient error.
3. A cancelled caller stops the retries immediately, and `Do` returns `context.Canceled`.
4. An expired deadline does the same with `context.DeadlineExceeded`, even when the backend wraps it in its own error.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
transient, transient, success   => nil after 3 attempts
```

**Example 2:**

```
caller cancels during attempt 2  => context.Canceled, no attempt 3
```

**Example 3:**

```
permanent error                  => that error, one attempt
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Retry needs two conditions** | Is this error retryable *and* is anyone still waiting? |
| 2 | **`ctx.Err()` between attempts** | The cheapest possible check, and the one that stops retry storms. |
| 3 | **Report the real reason** | Returning the backend error hides that the caller left; the retry layer above will try again. |
| 4 | **Retry amplification** | Attempts continue after the client has already re-sent the request elsewhere. |

## Hint

The loop asks whether the *error* is retryable. What second question does it never ask?

## Validate

```bash
make verify
go test -race ./...
```
