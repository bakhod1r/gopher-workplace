# Backoff That Can Be Cancelled

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

The outbox publisher retries a rejected record with exponential backoff. By the third retry the wait is seconds long, and during that wait a plain `time.Sleep` makes the process deaf: a shutdown signal, an expired budget, a client that hung up — none of them can be noticed until the sleep is over. The waiting must therefore be done against the context, and a wait that ends because the context ended is the end of the retry loop, not the start of another attempt.

## Task

Implement the exported function(s) in [retrybackoff.go](retrybackoff.go) so that:

1. Loop at most `attempts` times, returning `(attemptsMade, ctx.Err())` at the top of any iteration whose context is already finished.
2. Call `publish(ctx)`; on success return `(attemptsMade, nil)` immediately.
3. Skip the wait entirely after the final attempt, and return `(attempts, lastError)`.
4. Otherwise call `sleep(ctx, wait)`; if it returns an error, return it together with the attempts made so far.
5. Double `wait` after each completed backoff, starting from `base`.
6. `attempts <= 0` publishes nothing and returns `(0, nil)`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  PublishWithBackoff(live ctx, 3, 1s, publish accepted on try 3, sleep)
Output: 3, nil   (waits: 1s, 2s)
```

**Example 2:**

```
Input:  PublishWithBackoff(live ctx, 1, 1s, publish always rejected, sleep)
Output: 1, errBroker   (no wait at all)
```

**Example 3:**

```
Input:  PublishWithBackoff(live ctx, 3, 1s, publish that fails and trips shutdown, sleep)
Output: 1, context.Canceled   (one wait, then the loop ends)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellable waiting** | `select { case <-time.After(d): case <-ctx.Done(): }` is the only sleep a server should ever do. |
| 2 | **No wait after the last attempt** | The final backoff delays the error without ever being used. |
| 3 | **Injected clock** | Taking the wait as a function makes the retry policy testable without a single real second passing. |

## Hint

Track the attempts made separately from the loop bound: cancellation can end the loop between the publish and the wait.

## Validate

```bash
make verify
```
