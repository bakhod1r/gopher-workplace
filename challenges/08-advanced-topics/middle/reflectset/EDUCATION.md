# Assign A Field By Name

## Intuition

Every reflect panic here is a missing question. Ask them in order — is it a pointer, is it non-nil, is the target a struct, does the field exist, may I write it, is it the right kind — and the write at the end is unconditionally safe.

## Approach

1. `reflect.ValueOf(v)`; return false unless Kind is Pointer and it is not nil.
2. Take `Elem()`; return false unless it is a struct.
3. `FieldByName(field)`; return false unless `IsValid() && CanSet()` and Kind is Int.
4. `f.SetInt(int64(n))` and return true.

## Solution

```go
import "reflect"

// SetInt stores n in the named int field of the struct pointed at by v.
//
// It reports whether the assignment happened. It does not happen unless v is
// a non-nil pointer to a struct and the field exists, is exported, and is an
// int.
//
// Examples:
//
// 	SetInt(&s, "N", 5) => true, s.N == 5
func SetInt(v any, field string, n int) bool {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return false
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return false
	}
	f := rv.FieldByName(field)
	if !f.IsValid() || !f.CanSet() || f.Kind() != reflect.Int {
		return false
	}
	f.SetInt(int64(n))
	return true
}
```

## Walkthrough

`reflect.ValueOf(nil)` yields the zero Value whose Kind is Invalid, so the first check rejects it without a separate nil branch.

## Pitfalls

- Calling `Elem()` on a nil pointer, which yields an invalid Value and panics at FieldByName.
- Checking `CanSet` but not `Kind`, so `SetInt` panics on a string field.
- Using `CanAddr` instead of `CanSet`, which lets unexported fields through.
