# Unwinding The Stack

## Intuition

Opening resources builds a stack: each one may depend on the ones below it.
Closing therefore has to pop, not iterate — the cache is flushed while the
database is still up, the database is closed while its configuration still exists.

The error handling is the opposite of a start-up path. During start-up the first
failure ends the work, so the first error is the answer. During shutdown the work
must continue regardless, so every error is part of the answer. `errors.Join` is
the shape for "several things went wrong and they all happened".

## Approach

1. Walk `s.resources` from the last index down to zero.
2. Call `Close`, and on failure append `fmt.Errorf("facadeshutdown: %s: %w", …)`
   to a slice of errors — do not return.
3. Set `s.resources = nil` so the stack is empty and a second call is a no-op.
4. Return `errors.Join(errs...)`, which is `nil` when the slice is empty.

## Solution

```go
func (s *Stack) Close() error {
	var errs []error
	for _, r := range slices.Backward(s.resources) {
		if err := r.Close(); err != nil {
			errs = append(errs, fmt.Errorf("facadeshutdown: %s: %w", r.Name(), err))
		}
	}
	s.resources = nil
	return errors.Join(errs...)
}
```

The classic index loop is identical in effect:

```go
for i := len(s.resources) - 1; i >= 0; i-- { … }
```

## Walkthrough

Pushing `config`, `db`, `cache` and calling `Close` visits index 2 (`cache`),
1 (`db`), 0 (`config`). When `db` fails, its error is recorded and the loop still
reaches `config` — the exact case the old forward-and-return version leaked.

`errors.Join` returns `nil` for an empty slice, so the happy path needs no
special case. With two failures it returns an error whose message is the two
wrapped messages on separate lines, and whose `Is` walks both branches — which is
why the test finds *both* sentinels in one returned error.

Clearing `s.resources` makes the second `Close` iterate zero times: `defer
s.Close()` next to an explicit `s.Close()` is then safe, and no resource is closed
twice.

## Pitfalls

- Returning on the first failure, which abandons everything below it — the
  original bug.
- Closing in push order, tearing down a dependency while its dependants are live.
- Reversing with `slices.Reverse(s.resources)` in place, which mutates the stack
  and breaks the order if `Close` is called again or the slice is shared.
- Collecting errors but returning `errs[0]`, hiding the rest.
- Joining unwrapped errors, so the message never says which resource failed.
- Forgetting to clear the slice, so a second `Close` closes everything a second
  time — usually onto an already-closed handle.
- Building the joined error with string concatenation, which defeats `errors.Is`.
