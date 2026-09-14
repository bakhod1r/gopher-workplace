# Build Log Tail Shipper

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

The build agent streams a job's log lines to the shipper, which keeps only the last few for the failure view in the UI. The agent owns the stream: it produces the lines and closes the channel when the build ends. The shipper is a pure consumer.

Right now the shipper takes down the process at the end of every build.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [logshipper.go](logshipper.go) so that:

1. The last `keep` lines are returned, in order.
2. A stream shorter than `keep` returns everything it held.
3. A `keep` of zero or less drains the stream and returns nothing.
4. `ShipTail` never panics and never interferes with the agent's ownership of the channel.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  lines a,b,c keep 2
Output: [b c]
```

**Example 2:**

```
Input:  lines a keep 5
Output: [a]
```

**Example 3:**

```
Input:  lines a,b keep 0
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | The sender closes | Closing is a producer statement. A consumer that closes is asserting something it cannot know. |
| 2 | Bidirectional parameters lie | The parameter is `chan string`, so the compiler permits a close the design forbids; `<-chan string` would have prevented it. |
| 3 | `range` already saw the close | Falling out of the `range` means the channel is *already* closed — closing again is guaranteed to panic. |
| 4 | Draining is not closing | The `keep < 1` path shows the right way to discard a stream: read it to the end and let the producer close it. |

## Hint

By the time the `range` loop finishes, what state is `lines` already in? Who put it there?

## Validate

```bash
make verify
```
