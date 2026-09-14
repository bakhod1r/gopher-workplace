# The Order That Silently Did Not Happen

## Intuition

The failure is handled twice over — detected, formatted, logged, and the loop
even stops — and then the function falls out of the loop into `return nil`. Every
signal that something went wrong stays inside the process; the caller is told the
order succeeded.

This is the most common facade bug in production code, because the log makes it
*look* handled. Grepping the logs finds the error immediately, which is exactly
why nobody suspects the return value. A log line is an observation. An error
return is a decision the caller gets to make.

## Approach

1. Keep the log line — it is genuinely useful.
2. Replace `break` with a `return` of the wrapped error.
3. `%w` so `errors.Is` still finds the subsystem's own error.

## Solution

```go
if err := sub.Do(job); err != nil {
	c.log = append(c.log, fmt.Sprintf("%s failed: %v", sub.Name(), err))
	return fmt.Errorf("facadeswallowbug: %s: %w", sub.Name(), err)
}
```

## Walkthrough

With inventory succeeding and payment returning `errDeclined`: inventory logs
`inventory ok`; payment's `Do` returns the error, so the log gains
`payment failed: card declined` and the function returns
`facadeswallowbug: payment: card declined`.

`shipping` is never reached — as it was not before, since `break` also left the
loop. The only observable change is the return value, and it is the one the
customer's 200 response depended on.

Note the two different verbs. The log line uses `%v` because it is text for a
human. The returned error uses `%w` because a caller upstream may need to branch
on `errors.Is(err, ErrDeclined)` to decide between "retry" and "tell the user
their card was refused".

## Pitfalls

- Logging and continuing, so the remaining subsystems run on a failed order —
  strictly worse than the current bug.
- Returning the raw `err`, which drops the subsystem's name and leaves the caller
  guessing which one refused.
- Using `%v` in the returned error: same message, `errors.Is` silently broken.
- Returning a `bool` or a sentinel "something failed" value instead of the error,
  losing the cause.
- Removing the log line while adding the return — the diagnostic is still wanted.
- Collecting the error into a field for the caller to fetch later (`c.Err()`):
  the caller has to remember to ask, which is the same failure mode again.
