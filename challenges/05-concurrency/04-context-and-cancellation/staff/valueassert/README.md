# Value Assert

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The auth middleware annotates each request context with the caller's role, and `RoleOf` reads it back on every request — including the ones auth never touched. Health checks and the metrics endpoint arrive without a role; so does anything served before auth runs in the chain, and anything a test double or an older middleware version annotated differently.

`RoleOf` therefore has to *classify*, never panic. A panic here is a 500 on the health endpoint, which takes the instance out of the load balancer — an outage caused by the code that was supposed to be the safe path.

The code in [valueassert.go](valueassert.go) compiles and reads back roles that were properly set. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RoleOf` so that:

1. A role set by `WithRole` is read back unchanged.
2. A context with no role reports `RoleAnonymous`.
3. A value of an unexpected type under the key reports `RoleAnonymous` rather than panicking.
4. An explicit `nil` value reports `RoleAnonymous`.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RoleOf(WithRole(ctx, RoleAdmin))       => RoleAdmin
```

**Example 2:**

```
RoleOf(context.Background())            => RoleAnonymous
```

**Example 3:**

```
value under the key is a plain string   => RoleAnonymous
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Value` returns `any`, or nil** | An absent key yields a nil interface, and asserting on it panics. |
| 2 | **The comma-ok assertion** | `v, ok := x.(T)` turns "wrong type" from a panic into a branch. |
| 3 | **Untyped values are untrusted input** | Whatever else in the process can reach that key decides your type at runtime. |
| 4 | **Fail safe, not open** | The fallback must be the *least* privileged role. |

## Hint

`ctx.Value(k)` on a context that never had that key returns a nil interface. What does a single-value type assertion do with that?

## Validate

```bash
make verify
go test -race ./...
```
