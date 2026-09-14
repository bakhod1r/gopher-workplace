# Schema Migration Waves

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

The deploy runs the pending schema migrations. Migrations are grouped into waves by the planner: everything inside a wave is independent and can run at once, but a wave may depend on the tables and columns the previous wave created. So the runner needs concurrency *inside* a wave and a hard barrier *between* waves — and a failure anywhere must stop the plan before it makes the schema worse.

## Task

Implement the stubbed function in [dbmigrationwaves.go](dbmigrationwaves.go) so that:

1. Run every migration in a wave concurrently, and wait for all of them before starting the next wave.
2. Return the applied names in wave order, sorted within each wave.
3. The first failing migration ends the plan: later waves never run and the error comes back with a nil slice.
4. Return `ctx.Err()` with a nil slice when the caller's context is already finished.
5. Return `nil, nil` for an empty plan; empty waves contribute nothing.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ApplyWaves(live ctx, [["b" "a"] ["c"]], apply)
Output: ["a" "b" "c"], nil
```

**Example 2:**

```
Input:  ApplyWaves(live ctx, [["a"] ["bad-b"] ["c"]], apply)
Output: nil, errMigrate
```

**Example 3:**

```
Input:  ApplyWaves(cancelled ctx, [["a"]], apply)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Barrier | `wg.Wait()` at the end of each wave is the barrier; it is the whole reason waves exist. |
| 2 | Sequential outer, parallel inner | The outer loop is plain sequential Go — not every layer of a concurrent design needs goroutines. |
| 3 | Fail-fast between stages | Checking the recorded error after the barrier is simpler and more deterministic than cancelling mid-wave. |
| 4 | Stable output from parallel work | Sorting each wave's names gives a reproducible plan log without giving up concurrency. |

## Hint

One `sync.WaitGroup` and one `firstErr` per wave, all declared inside the outer `for _, wave := range waves` loop. Break out of the loop as soon as a wave reports an error.

## Validate

```bash
make verify
```
