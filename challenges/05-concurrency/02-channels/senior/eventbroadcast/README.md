# Chat Room Broadcast

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Every chat room keeps one buffered inbox per connected subscriber. The room's broadcaster pushes each event into every inbox in order, and closes the inboxes at the end of the feed so each subscriber's `range` loop finishes and its goroutine retires.

The implementation looks reasonable, but the second event never makes it out.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [eventbroadcast.go](eventbroadcast.go) so that:

1. Every subscriber receives every event, in order.
2. Each inbox is closed exactly once, after the whole feed has been delivered.
3. Broadcasting to subscribers with an empty feed closes the inboxes and nothing more.
4. `Broadcast` never panics.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  events e1,e2 to 2 inboxes
Output: both inboxes hold e1,e2 and are closed
```

**Example 2:**

```
Input:  events e1 to 1 inbox
Output: inbox holds e1 and is closed
```

**Example 3:**

```
Input:  no events, 2 inboxes
Output: both inboxes empty and closed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Close means "no more values" | Closing is a statement about the *whole stream*, not an acknowledgement of one delivery. |
| 2 | Send on a closed channel panics | It is one of the few unrecoverable channel misuses — the runtime cannot queue a value nobody will ever read. |
| 3 | Close at the end of the producer's life | The close belongs where the last send is known to have happened, which is after both loops. |
| 4 | Buffered inboxes | The buffer is what lets the broadcaster run ahead of a subscriber; it does not change who closes. |

## Hint

Ask what the close inside the inner loop is claiming. After delivering `e1` to an inbox, is the broadcaster really finished with that inbox?

## Validate

```bash
make verify
```
