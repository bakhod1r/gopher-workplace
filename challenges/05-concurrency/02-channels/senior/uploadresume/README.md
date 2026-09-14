# Multipart Upload Resume

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Resuming an interrupted upload means finding out which parts the store already has. The uploader streams the stored part IDs on a progress channel it owns — it produces them and closes the channel when it is done — and the resumer reads until it reaches the checkpoint it cares about.

Resuming an upload crashes the uploader.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [uploadresume.go](uploadresume.go) so that:

1. Part IDs are collected up to and including the checkpoint.
2. A checkpoint that never appears means the whole stream is collected.
3. An empty stream returns `nil`.
4. Neither the resumer nor the uploader panics; the uploader keeps ownership of the channel.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  progress p1,p2,p3, checkpoint p2
Output: [p1 p2]
```

**Example 2:**

```
Input:  progress p1,p2, checkpoint p9
Output: [p1 p2]
```

**Example 3:**

```
Input:  progress closed and empty
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Ownership is not shared | The uploader sends and closes; a consumer that closes is destroying a channel someone else is still using. |
| 2 | Send on a closed channel panics | The uploader's next send is what actually crashes, and its stack is nowhere near the bug. |
| 3 | Stopping early is `break` | Leaving a stream early is loop control; it says nothing about the stream's lifetime. |
| 4 | Bidirectional parameters | `chan string` allows the close that `<-chan string` would have caught at compile time. |

## Hint

The `break` on the next line already stops the read. What is the close adding — and who is still sending?

## Validate

```bash
make verify
```
