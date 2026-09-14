# Error Classify

## Intuition

`switch err { case context.Canceled: … }` compares interface values: it matches only if the error *is* that sentinel, with nothing around it. In a real service nothing arrives bare. Each layer adds context with `%w`, producing a `*fmt.wrapError` whose identity is not the sentinel's — so every wrapped cancellation and every wrapped deadline falls through to `KindOther`.

The consequence is asymmetric and nasty. Cancelled requests get retried, adding load exactly when clients are hanging up; timeouts get surfaced as generic backend errors, so the alert that should have fired for a slow dependency never does.

`errors.Is` walks the chain — through `Unwrap() error`, through `Unwrap() []error` for `errors.Join`, and through any custom `Is` method — which is precisely the question being asked: *is this error, somewhere in it, a cancellation?*

## Approach

1. Test with `errors.Is` instead of comparing.
2. Check `DeadlineExceeded` and `Canceled` explicitly; everything else is `KindOther`.
3. Keep the `nil` fast path above, unchanged.

## Solution

```go
if errors.Is(err, context.DeadlineExceeded) {
	return KindTimeout
}
if errors.Is(err, context.Canceled) {
	return KindCanceled
}
return KindOther
```

## Walkthrough

- `TestClassifyBareErrors` passes with the bug: unwrapped sentinels compare equal, which is exactly the shape a unit test reaches for first.
- `TestClassifyWrappedErrors` is the discriminator, including a double-wrapped case, because one level of unwrapping is a tempting half-fix.
- `TestJoinedErrorsAreClassified` covers `errors.Join`, which no `switch` can handle at any depth — the joined error's `Unwrap` returns a slice.
- `TestCancellationWinsOverPlainErrors` pins the precedence: a cancellation buried under a backend error still means "do not retry".
- Note the order of the two checks is deliberate. A context that was cancelled *and* timed out reports one `Err()`, but joined errors can carry both; checking the timeout first keeps retries conservative.

## Pitfalls

- `==` or a `switch` on wrapped errors — the defect here.
- `err.Error() == "context canceled"`: string matching breaks the moment a layer prefixes the message.
- One manual `errors.Unwrap` before comparing: fixes one level, not two, and not `Join`.
- `errors.As` with a target of the sentinel's type: `As` is for extracting a *typed* error, `Is` for identity.
