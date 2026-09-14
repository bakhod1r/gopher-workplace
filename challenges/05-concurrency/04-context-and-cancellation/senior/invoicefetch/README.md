# A Client That Forgot the Caller

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The billing page downloads a customer's invoice PDFs one at a time. The handler has a request deadline and customers frequently navigate away mid-page — yet the billing service still sees the full set of downloads for pages nobody is looking at, and requests that blew their deadline keep fetching afterwards.

The code in [invoicefetch.go](invoicefetch.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*InvoiceClient).FetchAll` so that:

1. Every fetch runs under the caller's context.
2. An already-closed page fetches at most once and reports `context.Canceled`.
3. A request past its deadline reports `context.DeadlineExceeded`.
4. The documents fetched before a failure are still returned, along with the error.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  FetchAll(ctx, 3 ids)
Output: 3 documents, nil
```

**Example 2:**

```
Input:  FetchAll(cancelled ctx, 3 ids)
Output: no documents, context.Canceled
```

_Explanation:_ the client reports the context error on the first call.

**Example 3:**

```
Input:  FetchAll(ctx, 3 ids), customer leaves after the first PDF
Output: 1 document, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Passing the caller's context** | A context parameter that never reaches the call it was meant to bound does nothing. |
| 2 | **`context.Background()`** | The root of a new tree: no deadline, no cancellation, no values. |
| 3 | **Client-side cancellation** | Well-behaved clients check `ctx.Err()` — but only the context you hand them. |

## Hint

`ctx` is a parameter of this method. Count how many times it is used.

## Validate

```bash
make verify
go test -race ./...
```
