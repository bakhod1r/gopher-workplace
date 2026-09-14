# A Bad Field Name Takes The Process Down

## Intuition

`reflect` separates three properties: does the value exist, is it addressable, and was it obtained through an exported field. `IsValid` answers the first. `SetInt` requires all three, and it enforces them with a panic rather than an error.

## Approach

1. Ask `CanSet` before writing.

## Solution

```go
if !f.CanSet() {
	return false
}
f.SetInt(n)
return true
```

## Walkthrough

`rv.FieldByName("hidden")` returns a valid `reflect.Value` of kind `int` — everything the checks above the markers test for — with its read-only flag set. `CanSet` reports false for it, and `SetInt` on it panics.

Note that `CanSet` also covers the addressability half: had the function been written to take the struct by value, `reflect.ValueOf(v).Field(0)` would be unaddressable and `CanSet` false even for an exported field. The guard is therefore one check for two distinct failure modes, which is why "recover from the panic instead" is the wrong repair — it turns a predictable answer into an exception path and still leaves the unaddressable case indistinguishable from success.

## Pitfalls

- `defer recover()` around the write, which hides the real question and catches unrelated panics.
- `sf.IsExported()` on the `StructField` alone, which is correct for exportedness and silent about addressability.
- Reaching for `unsafe` to write an unexported field; it works, and it breaks the invariant the type was written to keep.
