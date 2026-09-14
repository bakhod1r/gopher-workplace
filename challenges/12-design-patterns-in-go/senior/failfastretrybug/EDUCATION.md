# Retrying the Unretryable

## The bug

The loop asks only whether the error is nil:

```go
last = op(attempt)
if last == nil {
	return res, nil
}
if attempt < p.MaxAttempts {
	…sleep…
}
```

Every non-nil error is treated as worth another go. `Permanent` and `IsPermanent`
exist, are exported, are tested — and are never called by the one function whose
behaviour they were written to change.

## Why it looks correct

It is a correct *retry loop*. Attempt accounting, the sleep-only-between-attempts
condition, the `ErrExhausted` join on the way out: all right. The missing piece is
not a mistake inside the algorithm, it is a question the algorithm never asks.

That is also why review missed it. The diff that added `Permanent` was about
error types; the loop was already written and did not change. Both halves are
individually reviewable and individually fine.

In production the two failure modes look nothing alike. A flaky upstream gets
better with retries — that is the feature. A rotated credential gets *worse*: five
identical rejections per request, backoff turning a fast failure into a slow one,
and the upstream's lockout counter climbing at five times the rate anybody
calculated. The retry helper stops being a mitigation and becomes the incident.

## The fix

Ask the error whether another attempt could help:

```go
last = op(attempt)
if last == nil {
	return res, nil
}
if IsPermanent(last) {
	return res, last
}
if attempt < p.MaxAttempts {
	res.Slept = append(res.Slept, p.Backoff)
	if p.Sleep != nil {
		p.Sleep(p.Backoff)
	}
}
```

Two details matter as much as the check itself. The permanent error is returned
**bare**, not joined with `ErrExhausted` — "was refused" and "gave up" are
different outcomes, and only one of them means the dependency might be sick. And
the check sits *before* the sleep, so a refusal costs nothing: no wait, no
`res.Slept` entry.

`IsPermanent` uses `errors.As`, so the marker survives every `fmt.Errorf("…: %w", …)`
between the call site and here.

## Walkthrough

`TestPermanentFailureMidwayStopsImmediately` is the realistic shape: two timeouts
— genuinely worth retrying — and then a refusal. The fix stops at attempt 3, which
is neither "1" (the marker did not appear until then) nor "6" (the policy's
maximum). Only a check evaluated per attempt gets that right.

`TestPermanentFailureIsNotWrappedInExhausted` pins the outcome distinction. An
implementation that stops early but still joins `ErrExhausted` passes the attempt
count and lies to the caller: the alert fires as "upstream exhausted retries"
when the real message is "our credential is rejected".

`TestSuccessAfterAPermanentLookingRecovery` guards the shortcut of sniffing the
message text. The error says "permanent-ish blip" and is transient; only the
marker decides.

## Pitfalls

- `if strings.Contains(err.Error(), "permanent")`: brittle, and wrong in both
  directions.
- `if err == someSentinel`: fails as soon as anything wraps it — which is what the
  layer above always does.
- Checking permanence *after* the sleep, so a refusal still costs a backoff.
- Returning `errors.Join(ErrExhausted, last)` for the permanent case out of
  symmetry.
- Classifying at the call site (`Retry(p, op, retryable bool)`) instead of on the
  error: the caller cannot know, because the classification depends on what
  happened *inside* the call.
- Treating context cancellation as transient — it is the most permanent failure
  there is, and retrying it burns the remaining budget on calls nobody is waiting
  for any more.
- Counting a permanent failure as an attempt but not returning: the loop then
  continues, which is the original bug with extra bookkeeping.
