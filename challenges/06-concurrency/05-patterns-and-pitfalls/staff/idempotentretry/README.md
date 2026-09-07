# Idempotent Retry

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

A transient failure on a payment is ambiguous: the connection dropped, and the charge may or may not have been applied on the provider's side. There is no way to find out from here — which is exactly what the idempotency key is for. The provider applies at most one charge per key and returns the original result for a repeat, so a retry that presents the *same* key is the same charge, not a second one.

The code in [idempotentretry.go](idempotentretry.go) compiles, retries transient failures and stops on permanent ones. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Do` so that:

1. A charge that succeeds first time is applied once.
2. A retry after a failure that *did* apply results in exactly one charge.
3. A retry after a failure that did *not* apply still charges the customer once.
4. Two separate calls to `Do` remain two separate charges.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
attempt 1 applies then drops; attempt 2 retries  => one charge
```

**Example 2:**

```
attempt 1 is lost entirely; attempt 2 succeeds   => one charge
```

**Example 3:**

```
Do(100); Do(100)                                  => two charges
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Ambiguous failures** | A dropped response means "unknown", never "did not happen". |
| 2 | **The key identifies the operation** | Not the attempt — that is the whole mechanism. |
| 3 | **Scope of the key** | Generated once per logical charge, outside the retry loop. |
| 4 | **Retry needs idempotency** | Without it, retrying a write is a decision to duplicate it. |

## Hint

Attempt 1 charges under one key and drops. What key does attempt 2 present, and what does the provider make of it?

## Validate

```bash
make verify
go test -race ./...
```
