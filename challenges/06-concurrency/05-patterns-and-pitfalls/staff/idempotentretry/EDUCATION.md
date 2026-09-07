# Idempotent Retry

## Intuition

An idempotency key names *the operation*, not the attempt. Generating a fresh one inside the retry loop tells the provider "this is a new charge" every time — which is precisely the claim a retry must not make, because the previous attempt may have succeeded before the connection dropped.

The result is the classic double charge: the provider applied 2500 under `chg-1`, the response was lost, and the retry arrives under `chg-2` as an entirely unrelated charge. Nothing errors. The customer notices, weeks later, in their statement.

Hoisting the key above the loop makes every attempt the same operation. The provider then recognises the repeat, returns the original result, and the retry becomes what it was supposed to be: a way to find out what happened, not a way to make it happen again.

## Approach

1. Generate the key once, before the retry loop.
2. Present it on every attempt.

## Solution

```go
// One key for the whole charge: every attempt is the same charge.
key := NewKey()
```

## Walkthrough

- `TestSuccessfulChargeIsAppliedOnce` and `TestExhaustedAttemptsReportTheError` pass with the bug: with no successful retry, key reuse never comes up.
- `TestRetryAfterAnAmbiguousFailureChargesOnce` is the discriminator — the fake provider applies the charge *and then* fails, which is the case that cannot be distinguished from a lost request.
- `TestRetryAfterALostRequestStillCharges` covers the other side: reusing the key must not suppress a charge that never landed.
- `TestSeparateCallsUseSeparateKeys` rules out a "fix" that hard-codes one global key, which would make the second charge disappear.
- The provider is deliberately dumb — a map keyed by idempotency key — which is exactly the contract real payment APIs offer.

## Pitfalls

- Generating the idempotency key inside the retry loop — the defect here.
- Retrying a non-idempotent write without a key at all: the same defect with nothing to fix it.
- Deriving the key from the payload (`amount + customer`): two legitimate identical charges then collapse into one.
- Reusing a key across genuinely different operations: the provider returns the first result and the second operation silently never happens.
