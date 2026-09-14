# Invoice Mailer

**Level:** senior
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The invoice mailer renders and sends each invoice in a billing run and reports how many line items each one carried, which is reconciled against billing.

The code in [invoicemailer.go](invoicemailer.go) compiles, reads plausibly, and is wrong: the caller gets a copy of the results taken before the results existed. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `MailInvoices` so that:

1. Fan out one goroutine per invoice writing into the shared buffer.
2. Copy the buffer out **after** `wg.Wait()`, so the copy is of finished work.
3. Return the copy, in input order.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
MailInvoices([]string{"aa", "b"}, length) => [2 1]
```

**Example 2:**

```
MailInvoices([]string{"x"}, length)       => [1]
```

**Example 3:**

```
MailInvoices(nil, length)                 => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Publication point** | `Wait` is the boundary between "workers own this memory" and "the caller owns it". |
| 2 | **Copying a slice** | `append([]int(nil), s...)` copies the values it can see at that moment — no more. |
| 3 | **Statement order** | Both statements are right; only their order is wrong. |
| 4 | **Data race** | Copying while goroutines write is a concurrent read of the same memory, and `-race` says so. |

## Hint

Ask which values are in the buffer at the instant the copy is made.

## Validate

```bash
make verify
go test -race ./...
```
