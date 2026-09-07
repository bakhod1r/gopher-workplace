# Consumer Offset Commit

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

The stream consumer commits its partition offset every few messages rather than after each one, to keep the commit rate off the broker's back. Whatever is still uncommitted when the partition is revoked or the stream ends must be flushed — otherwise the group restarts from an old offset and reprocesses messages that were already handled.

After a clean end of stream, the last few messages are always replayed.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [gracefulflush.go](gracefulflush.go) so that:

1. The newest offset is committed after every `every` messages.
2. When the stream closes, a pending offset is committed before returning.
3. Nothing extra is committed when the stream ends exactly on a boundary.
4. An `every` of zero or less commits every offset.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  offsets 1,2,3 every 2
Output: [2 3]
```

**Example 2:**

```
Input:  offsets 1,2 every 2
Output: [2]
```

**Example 3:**

```
Input:  offsets 1 every 5
Output: [1]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Two shutdown paths | Close of the stream and the `stop` signal are different events that need the *same* flush. |
| 2 | Comma-ok is a shutdown path | `ok == false` is not just "loop ends"; it is the last moment anything can be committed. |
| 3 | Buffer state at exit | `seen > 0` is the question "is there uncommitted work?", and both exits must ask it. |
| 4 | At-least-once semantics | A dropped final commit is invisible until a restart replays the work. |

## Hint

Compare the `stop` arm with the end-of-stream arm. One of them flushes what is pending; the other just leaves.

## Validate

```bash
make verify
```
