# Value Key

## Intuition

`context.Value` looks its key up by interface equality: the dynamic *type* and the *value* must both match. A key of type `string` with the value `"tenant"` is therefore the same key no matter which package created it — and every package that reaches for a context key reaches for a short, obvious noun like `"tenant"`, `"user"`, or `"trace"`.

So the namespace is global and unprotected. The last middleware to store under that name wins, and this package silently reads its value. That is not a formatting mistake; in a multi-tenant service it is one customer's request being attributed to another.

Declaring an unexported key type fixes it by construction. No other package can name `ctxKey`, so no other package can produce a key equal to yours, however it spells its own strings.

## Approach

1. Declare an unexported struct type to serve as the key's type.
2. Use a value of that type as the key.
3. Keep the `, ok` form of the type assertion — cheap, and it keeps a wrong-typed value from panicking.

## Solution

```go
// ctxKey is unexported, so no other package can construct this key.
type ctxKey struct{}

// tenantKey identifies this package's value inside a context.
var tenantKey = ctxKey{}
```

## Walkthrough

- The round-trip and missing-value tests pass with the bug: in isolation a string key behaves perfectly.
- `TestForeignMiddlewareCannotOverwriteTheTenant` is the discriminator — it does nothing exotic, just what a second middleware does every day, and the tenant flips to another customer.
- `TestForeignValueOfAnotherTypeIsIgnored` covers the other half: with a shared key, `Tenant` would read an `int` and report `("", false)` for a request that *does* have a tenant.
- `TestNestedRequestsKeepTheirOwnTenant` guards the legitimate case — a sub-request re-scoping the tenant must still work, and the outer context must be unaffected, since `WithValue` derives rather than mutates.
- An empty struct is the conventional key type: zero-sized, allocation-free, and comparable.

## Pitfalls

- Basic types as context keys — the defect here; `staticcheck` flags it as SA1029.
- An exported key type or an exported key variable: other packages can then construct or overwrite your key deliberately.
- `var tenantKey = "tenant"` in a private variable: the *value* is still a plain string, so the collision remains.
- Naked type assertions (`ctx.Value(k).(string)`): a foreign value of another type panics instead of reporting absence.
- Putting request-scoped *data* in the context that the code actually depends on: keep it to values that travel with the request, and pass real arguments for everything else.
