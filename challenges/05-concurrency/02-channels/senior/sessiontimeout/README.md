# Session Logout Wait

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

The admin console can ask to be told when a user session ends. The session manager keeps one channel per live session and closes it on logout, so waiting for a logout is waiting for a close — with a budget, because the console cannot hold a request open for ever. An ID that is not in the table has already ended, or never existed, and must be answered at once.

Requests for unknown session IDs sit there until the budget expires.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [sessiontimeout.go](sessiontimeout.go) so that:

1. A session whose channel is closed reports `true`.
2. A session still active when the budget expires reports `false`.
3. An unknown session ID reports `false` immediately, without waiting.
4. A logout that happens during the wait is noticed.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  sessions {s1 logged out}, id s1, budget 1s
Output: true
```

**Example 2:**

```
Input:  sessions {s1 active}, id s1, budget 40ms
Output: false, after the budget
```

**Example 3:**

```
Input:  sessions {s1 active}, id s9, budget 30s
Output: false, immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | A missing map key gives the zero value | For a channel type that zero value is `nil`, and it looks exactly like a real channel. |
| 2 | Nil channels are never ready | The `select` arm exists but can never fire, so only the timer can end the wait. |
| 3 | Comma-ok on map lookups | `v, ok := m[k]` is how you tell "absent" from "present and zero". |
| 4 | Failure mode is latency | Nothing panics; the endpoint just becomes as slow as its own timeout. |

## Hint

What does `sessions[id]` evaluate to when `id` is not in the map, and what does receiving from that value do?

## Validate

```bash
make verify
```
