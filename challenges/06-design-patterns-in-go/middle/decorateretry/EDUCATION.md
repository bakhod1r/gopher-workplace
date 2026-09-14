# Retry Decorator

## Intuition

Retrying is policy; the operation is mechanism. Keeping them apart means the
operation stays a plain function and any call site can add or drop the policy by
wrapping or not wrapping.

The subtle part is the error contract. The caller has two different questions —
"did the policy run out?" and "what actually went wrong?" — so the final error has
to answer both. Wrapping `ErrGaveUp` alone loses the cause; returning the cause
alone loses the fact that retries were exhausted.

## Approach

1. Clamp `attempts` to at least 1.
2. Loop: run the op, count the call, return on success.
3. Return immediately when the error is `Permanent`.
4. Remember the error; after the loop, wrap `ErrGaveUp` and the last one together.

## Solution

```go
func Retry(op Op, attempts int, calls *int) Op {
	attempts = max(attempts, 1)
	return func(req string) (string, error) {
		var last error
		for range attempts {
			if calls != nil {
				*calls++
			}
			resp, err := op(req)
			if err == nil {
				return resp, nil
			}
			var p Permanent
			if errors.As(err, &p) {
				return "", err
			}
			last = err
		}
		return "", fmt.Errorf("%w: %w", ErrGaveUp, last)
	}
}
```

`errors.Join(ErrGaveUp, last)` works too; `fmt.Errorf` with two `%w` verbs keeps a
readable message.

## Walkthrough

`Retry(failsTwiceThenWorks, 5, &calls)`: attempts 1 and 2 fail and are recorded in
`last`, attempt 3 succeeds and returns straight away — `calls` is 3, not 5, because
the loop stops at the first success.

`Permanent` short-circuits through `errors.As`, which matches even when the operation
wrapped it further (`fmt.Errorf("get user: %w", Permanent{…})`). The error returned
is the original, so the caller's own `errors.As` still finds the `Permanent` and its
`Unwrap` still exposes the cause.

Because the loop state lives inside the returned closure, calling the decorated op
twice runs two independent retry sequences.

## Pitfalls

- `attempts` used directly, so `Retry(op, 0, …)` never calls the operation.
- Comparing with `err == ErrPermanent` or a type assertion instead of `errors.As`,
  which misses a wrapped `Permanent`.
- Returning only `ErrGaveUp`, so the caller cannot see what failed — or only the
  last error, so it cannot tell an exhausted retry from a single failure.
- `fmt.Errorf("%w: %v", ErrGaveUp, last)`: the `%v` breaks the chain for `errors.Is`.
- Keeping the attempt counter outside the returned closure, so the second call
  starts with the budget already spent.
- Counting attempts instead of invocations, so `*calls` disagrees with reality on
  an early success.
