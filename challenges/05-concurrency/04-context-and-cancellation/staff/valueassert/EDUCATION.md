# Value Assert

## Intuition

`ctx.Value(key)` is typed `any`, and for a key that was never set it returns a nil interface. A single-value type assertion on that panics — `interface conversion: interface {} is nil, not valueassert.Role` — and the same happens for any value of the wrong dynamic type.

Both are ordinary states, not corruption. Health checks and metrics endpoints run before auth is in the chain; test doubles and older middleware versions store a plain `string` where a `Role` is expected. Turning either into a panic converts "no role" into a 500, and the instance is pulled from the load balancer for a request that was supposed to prove it was healthy.

The comma-ok form is the whole fix, and the fallback must be the *least* privileged role: a value the code cannot understand must never be promoted to an understood one.

## Approach

1. Use the comma-ok type assertion.
2. Return `RoleAnonymous` when the assertion fails.
3. Otherwise return the role that was found.

## Solution

```go
role, ok := ctx.Value(roleKey{}).(Role)
if !ok {
	return RoleAnonymous
}
return role
```

## Walkthrough

- `TestRoleRoundTrip` passes with the bug — the happy path is exactly what a naked assertion handles.
- Each of the failure tests installs a `recover` and reports the panic as the failure, which is what makes the bug legible: the test names the operational consequence rather than the language mechanics.
- `TestForeignValueUnderTheKeyIsAnonymous` uses both a `string` (whose *underlying* type matches `Role`, and which still fails the assertion, because assertions compare named types) and an `int`.
- `TestNilValueIsAnonymous` covers middleware that deliberately stored nil.
- `TestDerivedContextsKeepTheRole` makes sure the fix does not lose the value in derived contexts — `WithCancel` keeps the value chain intact.

## Pitfalls

- Single-value type assertions on `ctx.Value` — the defect here.
- Recovering from the panic instead of avoiding it: a `recover` in the auth path hides the real cases and costs a stack unwind per request.
- Falling back to a privileged role when the value is unrecognisable: fail closed, not open.
- Asserting to the underlying type (`.(string)`) and converting: it would accept a value some unrelated package left under the key.
