# Assign A Field By Name

**Level:** middle
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A settings loader assigns values parsed from a file into a config struct chosen at runtime. Every guard it skips turns a bad config line into a panic inside reflect instead of an error message.

## Task

Implement [reflectset.go](reflectset.go):

1. Store `n` in the field named `field` of the struct `v` points at.
2. Report false without panicking when `v` is not a non-nil pointer to a struct.
3. Report false when the field is missing, unexported, or not an `int`.

Replace the stub body in [reflectset.go](reflectset.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  SetInt(&s, "N", 5)
Output: true, s.N == 5
```

**Example 2:**

```
Input:  SetInt(&s, "Name", 5)
Output: false
```

_Explanation:_ The field is a string.

**Example 3:**

```
Input:  SetInt(s, "N", 5)
Output: false
```

_Explanation:_ A value, not a pointer — nothing is addressable.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Settability** | Only a value reached through a pointer's Elem is addressable; CanSet reports it. |
| 2 | **FieldByName** | Returns the zero Value for a missing field — check IsValid before anything else. |
| 3 | **Unexported fields** | They are addressable but not settable, so CanSet catches them too. |

## Hint

Kind check, nil check, Elem, struct check, IsValid, CanSet, Kind — then SetInt.

## Validate

```bash
make verify
```
