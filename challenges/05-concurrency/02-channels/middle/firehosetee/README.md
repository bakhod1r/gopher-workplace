# Event Firehose Tee

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

The event firehose feeds two independent consumers: the archiver, which writes to cold storage, and the live dashboard. Both must see every event in order. Their speeds differ moment to moment, so the tee cannot insist on a fixed delivery order — whoever is ready first gets the event first.

## Task

Implement the stubbed function in [firehosetee.go](firehosetee.go) so that:

1. Every event is delivered to both outputs, in input order on each side.
2. The event goes to whichever side is ready first; the tee advances only once both have taken it.
3. Both channels are closed once `in` is drained.
4. Nothing is duplicated on one side or dropped on the other.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  e1,e2
Output: archive: e1 e2 | live: e1 e2
```

**Example 2:**

```
Input:  e1
Output: archive: e1 | live: e1
```

**Example 3:**

```
Input:  (none)
Output: both channels closed, empty
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `select` on sends | `select` arms can be sends as well as receives; that is what lets you offer a value to two consumers at once. |
| 2 | Nil disables an arm | Setting the local copy to `nil` after a successful send removes that arm, so the value is never sent twice. |
| 3 | Local channel copies | The `nil` trick must use per-event locals — nil out the field itself and you can never send again. |
| 4 | Ordering must not be assumed | `archive <- e` then `live <- e` deadlocks the instant the live side reads first. |

## Hint

Per event, copy both channels into `a` and `l`. Loop while either is non-nil with a two-arm `select` of sends, setting the arm you used to `nil`.

## Validate

```bash
make verify
```
