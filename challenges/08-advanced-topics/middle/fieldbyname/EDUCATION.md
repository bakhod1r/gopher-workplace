# Read A Struct Field When You Only Know Its Name

## Intuition

`reflect` gives you a runtime handle on a value: its kind, its type, and its fields. The handle is deliberately strict — asking a `reflect.Value` for a field when it is not a struct panics, and calling `Interface()` on an unexported field panics too. Every one of those panics has a predicate you can test first, so the whole function is a sequence of guards around two lookups.

## Approach

1. Reject `nil`, then take `reflect.ValueOf(v)`.
2. If the kind is `Pointer`, reject a nil pointer and dereference it.
3. If the kind is not `Struct`, report failure.
4. Look the field up by name; an invalid result means no such field.
5. Consult the *type*'s field to check `IsExported`, then return `Interface()`.

## Solution

```go
import "reflect"

// Get returns the value of the exported struct field called name.
//
// v may be a struct or a pointer to a struct; a nil pointer, a
// non-struct, a missing field and an unexported field all report
// (nil, false) instead of panicking.
//
// Examples:
//
// 	Get(struct{ N int }{7}, "N") => 7, true
func Get(v any, name string) (any, bool) {
	if v == nil || name == "" {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, false
	}
	sf, ok := rv.Type().FieldByName(name)
	if !ok || !sf.IsExported() {
		return nil, false
	}
	return rv.FieldByName(name).Interface(), true
}
```

## Walkthrough

For `Get(&user{Age: 45}, "Age")` the kind is `Pointer`, so `Elem()` produces the struct. `Type().FieldByName("Age")` returns a `StructField` with `ok == true` and `IsExported() == true`, so `FieldByName("Age").Interface()` yields `any(45)`.

For `"secret"` the lookup succeeds but `IsExported()` is false, and the function stops before `Interface()` — which would otherwise panic with "cannot return value obtained from unexported field".

## Pitfalls

- Calling `Interface()` on the field before the exported check; the panic happens there, not at the lookup.
- Forgetting the nil-pointer case: `rv.Elem()` on a nil pointer yields an invalid `Value`, and the kind check then reads `Invalid` rather than `Struct`.
- Passing an untyped `nil`: `reflect.ValueOf(nil)` is invalid, so `Kind()` is `Invalid` and every later call would panic.
