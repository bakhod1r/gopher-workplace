# Validate Before You Start

## Intuition

Fail fast is a shape, not a feeling: the check happens at the boundary, before any
resource exists, and the answer is complete. "Complete" is why this is a joined
error and not a `return err` on the first bad field — an operator who fixes the
name only to be told about the port has been made to deploy twice.

## Approach

1. Declare a `[]error` to collect into.
2. Append one sentinel per broken rule, in field order.
3. `return errors.Join(errs...)` — it yields `nil` for an empty slice, so the happy
   path needs no special case.

## Solution

```go
func Validate(c Config) error {
	var errs []error

	if c.Name == "" {
		errs = append(errs, ErrMissingName)
	}
	if c.Port < 1 || c.Port > 65535 {
		errs = append(errs, ErrBadPort)
	}
	if c.Workers < 1 {
		errs = append(errs, ErrNoWorkers)
	}
	if !strings.HasPrefix(c.Endpoint, "https://") {
		errs = append(errs, ErrBadEndpoint)
	}

	return errors.Join(errs...)
}
```

`strings` joins `errors` in the import block.

## Walkthrough

`Validate(Config{"", 0, 0, "ftp://x"})` appends all four sentinels. `errors.Join`
wraps them in a value whose `Error()` is the four messages newline-separated in
append order, and whose `Is` walks the list — so `errors.Is(err, ErrNoWorkers)` is
true even though it was the third failure. `Validate(valid)` appends nothing, and
`errors.Join()` of nothing is `nil`.

## Pitfalls

- `return ErrMissingName` on the first failure: the caller only ever learns about
  one field at a time.
- `errors.Join(errs)` — passing the slice as a single argument does not compile;
  it is variadic, so `errs...`.
- Returning `errors.Join(errs...)` into a non-nil `error` variable declared earlier
  and then testing `if errs != nil` — check the slice's length, or just return the
  join.
- `c.Port > 0` accepts 70000; the upper bound is part of the rule.
- `c.Workers != 0` accepts `-3`; the rule is a minimum, not an inequality.
- Comparing the endpoint with `strings.Contains(c.Endpoint, "https://")` — that
  passes `http://x?u=https://y`. A prefix rule wants `HasPrefix`.
- Validating inside the constructor *after* it has already dialled the endpoint:
  the check is correct but it is no longer failing fast.
