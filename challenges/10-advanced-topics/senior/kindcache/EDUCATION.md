# Look Up The Layout Once Per Type

## Intuition

Reflection is expensive per call and constant per type. Splitting the work along that line — walk once, look up forever after — removes the cost without changing the answer.

## Approach

1. `reflect.TypeOf(v)`; return nil when it is nil or not a struct Kind.
2. `cache.Load(t)`; on a hit return the stored slice.
3. Otherwise walk the fields, keeping `IsExported` ones, and `cache.Store`.

## Solution

```go
import (
	"reflect"
	"sync"
)

var cache sync.Map // reflect.Type -> []string

// Fields returns the exported field names of v's struct type.
//
// The name list depends only on the type, so it is computed once and cached;
// later calls for the same type do no reflection walk and no allocation.
//
// Examples:
//
// 	Fields(Point{}) => []string{"X", "Y"}
func Fields(v any) []string {
	t := reflect.TypeOf(v)
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	if got, ok := cache.Load(t); ok {
		return got.([]string)
	}
	names := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		if f := t.Field(i); f.IsExported() {
			names = append(names, f.Name)
		}
	}
	cache.Store(t, names)
	return names
}
```

## Walkthrough

A duplicate Store from two goroutines racing on a cold type is harmless — both computed the same list, and whichever lands is correct.

## Pitfalls

- Caching on `reflect.ValueOf(v)`, which is not comparable and differs per value.
- Returning the slice and letting callers append to it — the shared cap makes that visible to everyone.
- Using a plain map with no lock, which races the moment two goroutines miss at once.
