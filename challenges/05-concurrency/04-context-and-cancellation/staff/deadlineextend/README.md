# Deadline Extend

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Each downstream call gets a per-call budget so one slow backend cannot consume the whole request. The request's own deadline is the hard bound on top of that: a call may be given *less* time than the budget, never more.

The rule exists because of an incident. The search backend was given "just a little longer" than the request allowed, and the pool filled with connections waiting on answers for requests whose clients had already gone home.

The code in [deadlineextend.go](deadlineextend.go) compiles and applies the per-call budget correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Call` so that:

1. The per-call budget still bounds a call inside a long-lived request.
2. The request's deadline cuts a call short when it is nearer than the budget.
3. Cancelling the request stops the call immediately, with `context.Canceled`.
4. The call's own return value is passed through unchanged.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
request has 1h left, d = 20ms   => DeadlineExceeded after ~20ms
```

**Example 2:**

```
request has 20ms left, d = 1h   => DeadlineExceeded after ~20ms
```

**Example 3:**

```
cancel() during the call        => Call returns context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Deadlines only shrink** | The effective deadline is the earliest in the chain; a child can never buy more time. |
| 2 | **`context.WithoutCancel`** | Deliberately severs cancellation *and* the deadline — a real tool, and the wrong one here. |
| 3 | **Budget vs bound** | The per-call budget limits one hop; the request deadline limits the whole request. |
| 4 | **Orphaned work costs resources** | The connection, the buffer and the goroutine outlive the client that wanted them. |

## Hint

What does `context.WithoutCancel` keep from its parent, and what does it throw away? Which of those two does this function actually need?

## Validate

```bash
make verify
go test -race ./...
```
