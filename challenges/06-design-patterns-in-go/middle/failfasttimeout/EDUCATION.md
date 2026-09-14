# One budget for the whole call

## Intuition

`context.WithTimeout(parent, d)` does not mean "this call gets `d`". It means "this
call gets `d`, *or* whatever the parent had left, whichever runs out first". That
single property is what makes a deadline a ceiling that only ever gets tighter as
it travels down a call stack — and it is why deriving the budget once at entry is
enough to bound everything below.

The second idea is that cancellation is cooperative. Nothing preempts a running
step; the deadline only takes effect where somebody looks. A step looks via
`select` on `ctx.Done()`; the pipeline looks in the gap between steps. That gap
check is what stops step three from starting on an expired budget.

## Approach

1. Guard `p.budget <= 0` (`ErrNoBudget`) and `len(p.steps) == 0` (`ErrNoSteps`)
   before deriving anything — nothing has run, so `Result` is zero.
2. `ctx, cancel := context.WithTimeout(ctx, p.budget)` with `defer cancel()`.
   Shadowing the parameter is idiomatic and stops the un-deadlined context from
   being used by accident.
3. Loop over the steps. First `ctx.Err()`: non-nil means this step never starts —
   set `res.Failed` to its name and return that error. Then `s.Run(ctx)`: non-nil
   means the same name fails, return the error as-is. Otherwise append the name to
   `res.Completed`.
4. `Remaining`: `ctx.Deadline()`; no deadline is `-1`; otherwise `time.Until(d)`
   clamped at 0.

## Solution

```go
func (p *Pipeline) Run(ctx context.Context) (Result, error) {
	var res Result
	if p.budget <= 0 {
		return res, ErrNoBudget
	}
	if len(p.steps) == 0 {
		return res, ErrNoSteps
	}

	ctx, cancel := context.WithTimeout(ctx, p.budget)
	defer cancel()

	for _, s := range p.steps {
		if err := ctx.Err(); err != nil {
			res.Failed = s.Name
			return res, err
		}
		if err := s.Run(ctx); err != nil {
			res.Failed = s.Name
			return res, err
		}
		res.Completed = append(res.Completed, s.Name)
	}
	return res, nil
}

func Remaining(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return -1
	}
	if left := time.Until(deadline); left > 0 {
		return left
	}
	return 0
}
```

## Walkthrough

`TestBudgetIsSharedAcrossSteps` gives 60ms to two 40ms steps. Step `a` finishes at
40ms with 20ms left. Step `b` starts — the context is not done yet — and blocks in
its own `select`; at 60ms `ctx.Done()` fires, `b` returns `ctx.Err()`, and the
pipeline stops with `Failed: "b"`. Step `c` is never reached. A per-step timeout
would have given `b` a fresh 60ms and the call would have run 80ms+, which is what
the elapsed-time assertion catches.

`TestStepsAfterExpiryDoNotStart` isolates the gap check. Step `a` waits for
`ctx.Done()` and then returns `nil` — a successful step that happens to have eaten
the entire budget. Without the `ctx.Err()` check at the top of the loop, step `b`
would start on an expired context and (being a fast step) would even succeed,
returning a `nil` error for a call that is already over time.

`TestCallerDeadlineWinsWhenTighter` is the composition property: a 5-second budget
derived from a 30ms parent yields a 30ms context, because `WithTimeout` keeps the
earlier of the two deadlines. Nothing in `Run` has to compare them.

## Pitfalls

- `context.WithTimeout` inside the loop: every step gets the full budget again and
  the call is unbounded. This is the bug the puzzle is named after.
- `context.Background()` as the parent "because we have our own budget" — the
  caller's cancellation is now unreachable, and their deadline meaningless.
- Forgetting `defer cancel()`: `go vet`'s lostcancel check complains, and the timer
  outlives the call.
- Checking `ctx.Err()` only *after* running a step, so the next one still starts.
- Wrapping the returned errors (`fmt.Errorf("step %s: %w", ...)`) — fine in general,
  but the tests use `errors.Is`, so the chain must stay intact if you do.
- Appending to `Completed` before the step returns, which reports work that failed.
- `Remaining` returning a negative duration for an expired context; callers use it
  to size a sub-budget, and a negative one silently means "no deadline" in some
  APIs.
- Validating the budget *after* deriving the context, so `ErrNoBudget` arrives with
  a timer already running.
