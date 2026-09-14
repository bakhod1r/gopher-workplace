# Required Means Not Zero

**Level:** junior  
**Topic:** 12-design-patterns-in-go — fail fast

## Context

Jobs with an empty `Queue` used to be accepted and then sat in the scheduler
forever, because "" is a perfectly valid map key. The fix is a constructor that
refuses the job at the door. The subtlety is that Go's zero value means two
different things in the same struct: for `ID` and `Queue` it means *the caller
forgot*, and for `Attempts` and `Priority` it means *use the default*.

## Task

Implement the stubs in [failfastrequired.go](failfastrequired.go):

1. `(*MissingFieldError).Error` — a message naming the field and saying it is
   required.
2. `NewJob` — refuse the first required field left at its zero value (`ID`, then
   `Queue`), returning a `nil` job and a `*MissingFieldError`. Otherwise fill the
   optional zero fields with `DefaultAttempts` / `DefaultPriority` and return the
   job.

Only the zero value counts as missing: `" "` is a strange ID, not an absent one.
A non-zero optional field is kept exactly as given, negatives included.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewJob("j1", "email", 0, 0)
Output: &Job{ID: "j1", Queue: "email", Attempts: 3, Priority: 5}, nil
```

**Example 2:**

```
Input:  NewJob("j1", "email", 1, -2)
Output: &Job{ID: "j1", Queue: "email", Attempts: 1, Priority: -2}, nil
```

**Example 3:**

```
Input:  NewJob("", "", 0, 0)
Output: nil, &MissingFieldError{Field: "ID"}   // first required field wins
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fail fast** | A constructor that refuses bad input returns no object at all — half a `Job` is worse than none. |
| 2 | **Zero values** | `""` and `0` are real values; whether they mean "missing" is a decision the contract makes per field. |
| 3 | **Custom error types** | A struct error carries data (`Field`) the caller can act on, unlike a formatted string. |
| 4 | **Pointer receivers on errors** | `Error` on `*MissingFieldError` means the `error` value is `&MissingFieldError{…}`, which is what `errors.As` expects. |
| 5 | **`errors.As`** | Matching by type, not identity — the way callers recover the field name. |
| 6 | **Defaults vs validation** | Defaults are applied *after* the refusals, so a rejected call never runs them. |

## Hint

Two blocks, in this order: the refusals, then the defaults. Nothing is built until
the first block has passed.

## Validate

```bash
make verify
```
