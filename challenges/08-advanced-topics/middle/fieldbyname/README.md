# Read A Struct Field When You Only Know Its Name

**Level:** middle
**Topic:** 08-advanced-topics

## Context

A template renderer is handed an arbitrary config struct and a field name that came from a text file. The name may be misspelled, or may refer to a field the package keeps private. Neither case is allowed to bring the process down.

## Task

Implement [fieldbyname.go](fieldbyname.go):

1. Return the value of the exported field called `name`, together with `true`.
2. Accept a struct or a pointer to a struct; dereference the pointer before looking.
3. Return `(nil, false)` for a nil input, a nil pointer, a non-struct, a name no field carries, and an unexported field.

Replace the stub body in [fieldbyname.go](fieldbyname.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Get(user{Name: "ada", Age: 36}, "Age")
Output: 36, true
```

**Example 2:**

```
Input:  Get(user{secret: "hidden"}, "secret")
Output: nil, false
```

_Explanation:_ `secret` is unexported, and reading it would panic.

**Example 3:**

```
Input:  Get(42, "Name")
Output: nil, false
```

_Explanation:_ An int has no fields.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **reflect.Value kinds** | Check `Kind()` before calling a method that only some kinds support. |
| 2 | **Exported versus unexported** | `reflect.StructField.IsExported` tells you whether `Interface()` is legal. |
| 3 | **Indirection** | `reflect.Indirect` (or a `Ptr` kind check) turns a pointer value into the struct it points at. |

## Hint

`reflect.Value.FieldByName` returns a zero `Value` for a missing field, and `IsValid` reports that.

## Validate

```bash
make verify
```
