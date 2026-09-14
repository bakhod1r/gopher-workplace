# Retry Expiry

## Intuition

A retry decision has two inputs, and the planted code only consults one. "Is this error transient?" is necessary but not sufficient; the other half is "is anyone still waiting for the answer?" A backend that is failing will keep returning `ErrUnavailable` for as long as you keep asking, so the error alone can never end the loop — it will run to `attempts` regardless of whether the caller is still there.

The consequence lands exactly when it hurts. During an incident, clients time out and retry through the load balancer while this loop keeps hammering the same failing backend on behalf of requests nobody is waiting for. That is retry amplification, and it is how a degraded dependency becomes a dead one.

Returning `ctx.Err()` rather than the backend error matters too: it tells the layer above that this request ended because the caller left, not because the backend failed — so that layer does not retry in turn.

## Approach

1. After a failed attempt, check `ctx.Err()`.
2. If the context is done, return its error immediately.
3. Otherwise apply the existing retryability rule.

## Solution

```go
if ctxErr := ctx.Err(); ctxErr != nil {
	return ctxErr
}
if !errors.Is(err, ErrUnavailable) {
	return err
}
```

## Walkthrough

- The success, permanent-error and exhausted-attempts tests all pass with the bug: with a live caller the missing check changes nothing.
- `TestCallerGoneStopsTheRetries` is the discriminator, and it asserts both halves — the attempt count (no work after the caller left) and the error identity (the reason reported upwards).
- `TestDeadlineStopsTheRetries` has the backend wrap the expiry in its own error, so a "fix" that only inspects the returned error would have to unwrap it; consulting the context directly is simpler and always correct.
- The attempt cap of 1_000 against a 20ms budget is what makes the amplification visible: the buggy version burns through the lot.
- Checking after the attempt rather than before it keeps the first attempt unconditional, which is what a caller with an already-tight deadline expects.

## Pitfalls

- Deciding retries from the error alone — the defect here.
- Returning the backend error after the context ended: the caller above cannot tell the two apart and retries again.
- Checking `ctx.Err()` only before the loop: the caller usually leaves *during* the retries, not before them.
- Sleeping between attempts without watching `ctx.Done()`: the loop then reacts one backoff late — see [sleepcancel](../sleepcancel).
