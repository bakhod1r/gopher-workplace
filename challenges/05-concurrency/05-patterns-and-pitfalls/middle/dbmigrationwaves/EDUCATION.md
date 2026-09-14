# Schema Migration Waves

## Intuition

The word "concurrent" applies to a *layer*, not to a program. Here the inner layer is concurrent because the migrations in a wave cannot see each other, and the outer layer is strictly sequential because wave two reads what wave one wrote. `wg.Wait()` sitting at the bottom of the outer loop body is the barrier that keeps those two truths compatible.

## Approach

1. Guard the finished context and the empty plan.
2. For each wave: skip it if empty; otherwise `wg.Add(1)` and launch a goroutine per migration.
3. Each goroutine calls `apply`; on error it records `firstErr` under a mutex; on success it appends the name to that wave's slice, also under the mutex.
4. `wg.Wait()` — the barrier. If the wave reported an error, return it with a nil slice.
5. Otherwise sort the wave's applied names and append them to the plan log; continue with the next wave.

## Solution

```go
func ApplyWaves(ctx context.Context, waves [][]string, apply func(context.Context, string) error) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(waves) == 0 {
		return nil, nil
	}

	var applied []string
	for _, wave := range waves {
		if len(wave) == 0 {
			continue
		}

		var mu sync.Mutex
		var firstErr error
		done := make([]string, 0, len(wave))

		var wg sync.WaitGroup
		for _, name := range wave {
			wg.Add(1)
			go func(name string) {
				defer wg.Done()
				err := apply(ctx, name)

				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					if firstErr == nil {
						firstErr = err
					}
					return
				}
				done = append(done, name)
			}(name)
		}
		wg.Wait()

		if firstErr != nil {
			return nil, firstErr
		}

		sort.Strings(done)
		applied = append(applied, done...)
	}

	if applied == nil {
		applied = []string{}
	}
	return applied, nil
}
```

## Walkthrough

With three waves of 25 migrations, the runner starts 25 goroutines, blocks on `wg.Wait()`, and only then starts the next 25. The barrier test proves it: each migration checks that `finished` is already at least `wave * 25` before it does anything, and a runner that fanned out across wave boundaries would light that counter up immediately.

When wave two contains `bad-c`, `wg.Wait()` still returns — the goroutines of that wave all finish — but `firstErr` is set, so the function returns before wave three is even looked at. That is why the counter test sees exactly three `apply` calls: two in wave one plus the failing one.

## Pitfalls

- Launching all waves at once and hoping the database sorts out the dependencies: wave two runs against a schema that does not exist yet.
- `return` inside a wave goroutine expecting to end the function: it ends only that goroutine, and the barrier still waits.
- Appending to `done` without the mutex: a slice-append race, and the plan log comes out corrupted.
- Reporting the migrations of a failed wave as applied: the operator retries the plan against a schema that is half-migrated.
