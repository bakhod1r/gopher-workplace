# Presence Fan-out

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The hub broadcasts presence updates to connected clients. Clients come and go constantly — a phone loses signal, a tab closes — and each one runs a goroutine ranging over its channel until the hub says there is nothing more coming.

Disconnecting therefore has two halves: stop delivering to that client, *and* end its stream so the goroutine reading it can exit. A subscription that is removed but never ended holds a goroutine and a socket for the life of the process, once per disconnect.

The code in [presencefanout.go](presencefanout.go) compiles, broadcasts correctly and stops delivering to a disconnected client. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Unsubscribe` so that:

1. Connected clients receive every update; a full buffer drops rather than blocks.
2. Unsubscribing ends the client's stream, so a `for range` over it returns.
3. An unsubscribed client receives no further updates, and the others still do.
4. Unsubscribing twice, or with an unknown id, is harmless.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
id, ch := h.Subscribe(4); h.Unsubscribe(id)  => the range over ch ends
```

**Example 2:**

```
h.Unsubscribe(id); h.Publish("x")             => that client gets nothing
```

**Example 3:**

```
h.Unsubscribe(id); h.Unsubscribe(id)          => harmless
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Close ends a `for range`** | Removing the reference does not; the reader has no way to notice. |
| 2 | **The sender closes** | The hub owns the channel, so the hub is the one that may close it. |
| 3 | **Close exactly once** | Look the subscription up first; a second close panics. |
| 4 | **Churn multiplies leaks** | One held goroutine per disconnect, and disconnects are the normal case. |

## Hint

The client's goroutine is blocked in `for range ch`. What does deleting the map entry tell it?

## Validate

```bash
make verify
go test -race ./...
```
