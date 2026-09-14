# Blocked on a Receipt Nobody Wants

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The outbox is drained in the background, publishing one receipt per delivered message on an unbuffered channel so the reader sets the pace. When a reader gives up and cancels, its drain goroutine never comes back: the process accumulates one blocked goroutine — and one SMTP client — per abandoned drain.

The code in [mailerdrain.go](mailerdrain.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DrainMailbox` so that:

1. Receipts are published in order, one per delivered message.
2. Publishing a receipt must also watch `ctx.Done()`, so a departed reader cannot strand the goroutine.
3. The goroutine returns — closing both channels — when the context ends, when the client fails, or when the outbox is empty.
4. A send failure stops the drain with no further receipts.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  DrainMailbox(ctx, 3 mails, ok client)
Output: ["mail-0" "mail-1" "mail-2"], then both channels close
```

**Example 2:**

```
Input:  DrainMailbox(ctx, 3 mails, client refusing mail-1)
Output: ["mail-0"], then both channels close
```

**Example 3:**

```
Input:  cancel the context and stop reading
Output: done closes anyway
```

_Explanation:_ the goroutine must not block on the unbuffered send.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Blocking sends** | An unbuffered send parks until a receiver arrives — forever, if nobody ever does. |
| 2 | **`select` on send** | A send is a `select` case, so it can be raced against `ctx.Done()`. |
| 3 | **Proving a goroutine exited** | A `done` channel closed on return is a signal the caller can wait on without consuming work. |

## Hint

The client never blocks. Find the other line in the loop that can.

## Validate

```bash
make verify
go test -race ./...
```
