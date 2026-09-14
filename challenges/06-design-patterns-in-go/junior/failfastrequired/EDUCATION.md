# Required Means Not Zero

## Intuition

The zero value is Go's blank cheque: it is what you get when nobody wrote
anything. A required field treats that blank as an error; an optional field treats
it as consent to the default. The constructor is the only place that distinction
is cheap to enforce, because after it returns nobody can tell an unset field from
a deliberately empty one.

## Approach

1. Check `id`, then `queue`; return `nil, &MissingFieldError{Field: …}` on the
   first empty one.
2. Substitute `DefaultAttempts` / `DefaultPriority` for zero optional fields.
3. Build and return the job.

## Solution

```go
func (e *MissingFieldError) Error() string {
	return fmt.Sprintf("missing required field %q", e.Field)
}

func NewJob(id, queue string, attempts, priority int) (*Job, error) {
	if id == "" {
		return nil, &MissingFieldError{Field: "ID"}
	}
	if queue == "" {
		return nil, &MissingFieldError{Field: "Queue"}
	}

	if attempts == 0 {
		attempts = DefaultAttempts
	}
	if priority == 0 {
		priority = DefaultPriority
	}

	return &Job{ID: id, Queue: queue, Attempts: attempts, Priority: priority}, nil
}
```

`fmt` is the only import.

## Walkthrough

`NewJob("", "", 0, 0)` hits the first guard and returns immediately — the queue is
also missing, but the contract reports the first one, and the caller will be back
after they fix it. `NewJob("j1", "email", 1, -2)` passes both guards; `attempts`
is `1` and `priority` is `-2`, neither is zero, so both survive untouched. Only
`NewJob("j1", "email", 0, 0)` reaches the substitutions.

## Pitfalls

- Returning `&Job{}, err` instead of `nil, err`: the caller now holds a job that
  looks usable.
- Applying the defaults before the guards — harmless here, but it is the habit that
  produces half-initialised objects when the defaults do real work.
- Treating `attempts < 1` as unset, which silently rewrites a caller's deliberate
  `-1` into `3`.
- `strings.TrimSpace(id) == ""` — a different, defensible rule, but not this
  contract; the test pins `" "` as a valid ID.
- A value receiver `func (e MissingFieldError) Error()`, so `errors.As(err,
  &mfe)` with `mfe *MissingFieldError` never matches.
- `errors.New("missing " + field)` — the message is fine, but the field is now
  only recoverable by string surgery.
- Checking `queue` before `id`, which flips the reported field when both are empty.
