# Re-derive Background

## Intuition

Cancellation in Go is not ambient — it flows along the edges of the context tree you build. Derive a child from the caller's context and cancellation reaches it. Derive it from `context.Background()` and you have created a *root*: a new tree with no parent, unreachable from the caller's cancel function no matter how deep in the call stack you are.

What makes this defect a staff-level one is that the result still looks supervised. The attempt has a deadline. `ctx.Deadline()` returns true. Tests that assert "every attempt is bounded" pass. The only thing missing is the edge back to the caller, and its absence shows up as a per-attempt timeout's worth of wasted work for every abandoned request — at scale, a process full of goroutines serving nobody.

## Approach

1. Derive the attempt context from the caller's context: `context.WithTimeout(ctx, perAttempt)`.
2. Keep cancelling it after each attempt, so the timer is released rather than held for the ladder's lifetime.
3. Keep the post-attempt `ctx.Err()` check, which turns caller cancellation into the returned error rather than another retry.

## Solution

```go
func Call(ctx context.Context, attempts int, perAttempt time.Duration, do Attempt) error {
	if attempts <= 0 {
		return ErrAttemptsExhausted
	}

	for i := 1; i <= attempts; i++ {
		attemptCtx, cancel := context.WithTimeout(ctx, perAttempt)

		err := do(attemptCtx, i)
		cancel()

		if err == nil {
			return nil
		}
		if parentErr := ctx.Err(); parentErr != nil {
			return parentErr
		}
	}
	return ErrAttemptsExhausted
}
```

## Walkthrough

- Every case in `TestCall` passes with the bug in place, including the assertion that each attempt has a deadline — which is exactly why the defect ships.
- `TestCallerCancellationReachesTheAttempt` waits until the first attempt has genuinely started (a channel handshake, not a sleep), then cancels. With the bug, the attempt blocks on a context that nothing will ever cancel, and the bounded wait reports it.
- The pressure test abandons 20_000 calls before they start and requires each to come back `context.Canceled`, then settles the goroutine count.
- Note the `perAttempt` of one hour throughout: the tests never rely on a timer firing, so they assert propagation rather than wall-clock timing.

## Pitfalls

- `context.TODO()` in place of `Background()` — identical breakage, plus a comment implying it is temporary.
- Passing the caller's context but forgetting `cancel()`, which leaks a timer per attempt.
- "Fixing" it by shortening `perAttempt` so abandoned work dies sooner: that trades a correctness bug for a latency budget, and the goroutines still outlive their callers.
- Re-deriving from `Background` deliberately for detached work — legitimate, but then use `context.WithoutCancel(ctx)` so values survive, and give the detached work its own lifetime.
