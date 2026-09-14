# A Bad Field Name Takes The Process Down

**Level:** senior  
**Topic:** 08-advanced-topics

## Context

A configuration loader sets struct fields by name through reflection. It validates that the field exists and that its kind is right, and then it writes. The first time someone names an unexported field in a config file, the process panics with "reflect: reflect.Value.SetInt using value obtained using unexported field" — a caller's typo turned into a crash, in a function whose contract says it returns `false` for anything it cannot do.

## Task

Fix the single planted bug in [setcheck.go](setcheck.go):

1. Find and fix the one bug so an unexported field reports `false` instead of panicking.
2. Writing an exported `int` field must still work and still report `true`.
3. The existing refusals — missing field, wrong kind, non-pointer, nil — must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  SetInt(&T{}, "N", 7)
Output: true, N == 7
```

**Example 2:**

```
Input:  SetInt(&T{}, "hidden", 7)
Output: false, hidden == 0
```

**Example 3:**

```
Input:  SetInt(&T{}, "missing", 7)
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`CanSet`** | The one question that covers addressability and exportedness together; asking it is cheaper than recovering from a panic. |
| 2 | **`IsValid` is not enough** | An unexported field is a perfectly valid `reflect.Value` — it is just read-only. |
| 3 | **Reflection panics are not errors** | Nothing returns them; a library that reflects over caller-supplied names must check before it writes. |

## Hint

The checks above the markers establish that the field exists and has the right kind. They establish nothing about writing.

## Validate

```bash
make verify
```
