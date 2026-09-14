# Dead-Letter Drain On Shutdown

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

The dead-letter worker must not lose messages when the pod is drained. The orchestrator closes a `stop` channel; the worker stops accepting new arrivals but still empties whatever is already buffered before it exits, so nothing is lost between the SIGTERM and the process ending.

Pods now hang in `Terminating` until the kubelet kills them.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [deadletterdrain.go](deadletterdrain.go) so that:

1. Messages are collected until the queue is closed and drained.
2. On `stop`, everything already buffered is collected — and then the drain returns.
3. A `stop` with an empty queue returns immediately.
4. `nil` is returned when nothing was collected.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  queue m1,m2 (closed), stop open
Output: [m1 m2]
```

**Example 2:**

```
Input:  queue m1 buffered and open, stop closed
Output: [m1]
```

**Example 3:**

```
Input:  queue empty and open, stop closed
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Draining needs a non-blocking receive | "Is there anything left?" is `select` + `default`; without it the loop waits for a message that will never come. |
| 2 | Two kinds of empty | A closed empty channel ends the loop; an *open* empty one blocks for ever. Shutdown must handle both. |
| 3 | Nested selects | The inner loop changes the policy from "wait for work" to "take what is here", which is the whole meaning of a drain. |
| 4 | Termination as a requirement | A shutdown path that can block is worse than one that drops data: the orchestrator escalates to SIGKILL. |

## Hint

The inner loop keeps pulling messages. What is supposed to happen on the iteration where the queue has nothing left but is still open?

## Validate

```bash
make verify
```
