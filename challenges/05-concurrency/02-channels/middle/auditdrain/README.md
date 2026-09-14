# Audit Log Drain On Shutdown

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

The audit shipper must not lose events when the pod gets a SIGTERM. The orchestrator closes a `stop` channel; the shipper stops accepting anything new but still flushes whatever is already sitting in the in-memory queue before the process exits.

## Task

Implement the stubbed function in [auditdrain.go](auditdrain.go) so that:

1. Events are collected until `events` is closed and drained, or `stop` is closed.
2. Closing `stop` triggers a **drain**: keep taking events while the channel still has buffered ones, then return.
3. Return `nil` (not an empty non-nil slice) when nothing was ever collected.
4. Never block once `stop` is closed and the queue is empty.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  events: login,grant,revoke (closed), stop open
Output: [login grant revoke]
```

**Example 2:**

```
Input:  events: login,grant (buffered, still open), stop closed
Output: [login grant]
```

**Example 3:**

```
Input:  events: empty and open, stop closed
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Close as a broadcast | A closed `stop` channel is receivable forever by every goroutine — that is how one signal reaches many. |
| 2 | `select` with `default` | A non-blocking receive is the only way to ask "is anything left?" without risking a block. |
| 3 | Comma-ok inside `select` | `e, ok := <-events` distinguishes a real event from a closed stream while another arm is armed. |
| 4 | Drain semantics | Shutdown means stop *waiting*, not stop *reading*; the drain loop is what makes it lossless. |

## Hint

Two nested `select`s. The outer one races `events` against `stop`. The `stop` arm enters an inner loop whose `select` has a `default` — it keeps pulling buffered events and returns the moment the channel is empty or closed.

## Validate

```bash
make verify
```
