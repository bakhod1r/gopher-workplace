# Receipt Mailer

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

At close of business the billing job mails a receipt for every order of the day. A bounced address is normal and must not stop the run — but finance wants one error at the end listing every order that failed, in the same order as the order book, so it can be diffed against yesterday's report.

## Task

Implement the exported function(s) in [receiptmailer.go](receiptmailer.go) so that:

1. Mail every order in its own goroutine, joined with a `sync.WaitGroup`.
2. Store each result in `errs[i]` of a pre-sized `[]error` — never append.
3. Attempt every order even after earlier ones fail.
4. Return `errors.Join(errs...)`, which drops the nils and returns nil when they are all nil.
5. Return nil for an empty order list.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  MailReceipts([]string{"ord-1", "ord-2"}, mail)
Output: <nil>
```

**Example 2:**

```
Input:  MailReceipts([]string{"a-bad", "ord-2", "z-bad"}, mail)
Output: "a-bad: mailbox unavailable\nz-bad: mailbox unavailable"
```

**Example 3:**

```
Input:  MailReceipts(nil, mail)
Output: <nil>
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Partial failure aggregation** | `errors.Join` turns N results into one error and keeps `errors.Is` working on each part. |
| 2 | **Per-index result slots** | Writing `errs[i]` from goroutine `i` needs no lock and preserves input order for free. |
| 3 | **Nil handling in `Join`** | Nil entries are skipped; all-nil yields nil, so no special case is needed. |
| 4 | **Fail-slow semantics** | Unlike a first-error abort, every order must still be attempted. |

## Hint

`errors.Join` already ignores nil arguments — so write the raw result of `mail` into the slot, success or failure, and let `Join` do the filtering after `Wait`.

## Validate

```bash
make verify
```
