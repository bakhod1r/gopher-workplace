# CSV Contact Import Pipeline

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

Sales uploads a CSV of contacts. The importer reads it, parses each row, and inserts the valid ones — three stages that overlap, so parsing row 40 happens while row 39 is being written to the database. A malformed row or a duplicate must abort the whole import: the reader has to stop immediately rather than stream another ten thousand rows into a pipeline that is already doomed.

## Task

Implement the stubbed function in [csvimportstages.go](csvimportstages.go) so that:

1. Build a three-stage pipeline: a reader that emits `(line number, raw)` starting at line 1, a parse stage, and an insert stage.
2. Return the inserted IDs in file order.
3. The first parse or insert error cancels the pipeline and is returned with a nil slice.
4. No stage may be left blocked on a send after an early exit.
5. Return `ctx.Err()` with a nil slice for an already-finished context, and `nil, nil` for an empty upload.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ImportContacts(live ctx, ["a@x" "b@x"], parse, insert)
Output: ["row1:a@x" "row2:b@x"], nil
```

**Example 2:**

```
Input:  ImportContacts(live ctx, ["a@x" "nope" "c@x"], parse, insert)
Output: nil, errParse
```

**Example 3:**

```
Input:  ImportContacts(cancelled ctx, ["a@x"], parse, insert)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Pipeline stages | One goroutine per stage joined by channels: overlap without losing order. |
| 2 | Close propagation | Each stage `defer close`es the channel it owns, so the close travels downstream and ends every `range`. |
| 3 | Cancel-aware sends | `select { case out <- v: case <-ctx.Done(): return }` is what lets an upstream stage abandon a stalled downstream one. |
| 4 | Draining before returning | After an early `break`, ranging the rest of the channel unblocks any stage still holding a value. |

## Hint

The final stage runs on the calling goroutine, which is what preserves order. On error, `break` out of the loop, then `for range rows {}` to drain before you return.

## Validate

```bash
make verify
```
