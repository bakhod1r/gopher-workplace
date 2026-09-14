# The Injectable Global Clock

**Level:** junior  
**Topic:** 06-design-patterns-in-go — singleton

## Context

`time.Now()` scattered through the codebase makes anything time-dependent untestable.
One process-wide clock behind a package function fixes that: production keeps the
real clock, and a test swaps in a fixed or stepping one for the duration of the test.

## Task

Implement the stub(s) in [singletonclock.go](singletonclock.go):

1. Implement `Fixed.Now` and `Stepper.Now` (first call reports `Start`, each later
   call adds `Step`).
2. Implement `Set`, which installs a clock and returns a function restoring the
   previous one. `Set(nil)` installs the real clock.
3. Implement `Now` and `Since`, both reading through the installed clock.

Nested `Set` calls must unwind correctly: restoring the inner one brings back the
outer one, not the real clock.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
restore := Set(Fixed{T: base})
Now()
Output: base
```

**Example 2:**

```
restoreOuter := Set(Fixed{T: outer}); restoreInner := Set(Fixed{T: inner})
restoreInner(); Now()
Output: outer
```

**Example 3:**

```
Set(&Stepper{Start: base, Step: time.Minute})
Since(base); Since(base)
Output: 0, then 1m0s
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | A single process-wide instance behind package functions — with a seam for replacing it. |
| 2 | **Dependency injection at the seam** | The singleton is the default, not a hard-coded dependency; that is what makes it testable. |
| 3 | **Restore closures** | Capturing the previous value and returning an undo keeps `Set` composable with `defer`. |
| 4 | **Interfaces for time** | Depending on `Clock` rather than `time.Now` is what lets a test control the clock at all. |
| 5 | **Pointer vs value receivers** | `Stepper` counts calls, so its `Now` needs a pointer receiver; `Fixed` does not. |
| 6 | **Nil defaults** | `Set(nil)` must mean "back to real", never "no clock" — `Now` may not panic. |

## Hint

`Set` reads the current clock before it writes the new one.

## Validate

```bash
make verify
```
