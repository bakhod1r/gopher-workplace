# Session Logout Wait

## Intuition

Go's map lookup never fails; it produces a zero value. For a channel that zero value is nil, and a nil channel is not an error you can catch — it is a receive that can never complete. The bug therefore turns "unknown session" into "wait the full budget and then say no".

## Approach

1. Use the comma-ok form of the map lookup.
2. When the key is absent, return `false` immediately.
3. Leave the timer logic alone: it is correct for real sessions.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	logout, known := sessions[id]
	if !known {
		return false
	}
	// CHANGE CODE ABOVE THIS LINE

	timer := time.NewTimer(budget)
	defer timer.Stop()
```

## Walkthrough

Asked about `s9`, which is not in the table, the buggy version binds `logout` to nil. The `select` has one arm that can never be ready and one timer, so it waits the whole 30-second budget before returning `false` — correct answer, useless latency, and a console request held open the entire time. With the comma-ok check the same call returns instantly, while a real session still waits properly: closed channel wins immediately, active session times out on the budget, and a logout during the wait is seen the moment it happens.

## Pitfalls

- Checking `logout == nil` instead of using comma-ok: equivalent here, and it silently conflates "absent" with "present but nil", which are different bugs upstream.
- Returning `true` for an unknown session on the theory that it must already be logged out — the contract says `false`.
- Dropping the timer arm so the wait is unconditional: a nil channel then hangs the request for ever instead of for the budget.
- Using `time.After` in place of the timer and forgetting that it cannot be stopped early.
