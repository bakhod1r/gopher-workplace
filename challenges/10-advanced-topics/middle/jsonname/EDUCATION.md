# The Name The Encoder Would Use

## Intuition

The encoder answers one question — what do I call this field — by consulting the tag, then falling back to the field name. Following the same order reproduces it exactly.

## Approach

1. Return `"", false` for an unexported field.
2. `Tag.Lookup("json")`; on a miss return the field name.
3. `strings.Cut` at the comma; a whole tag of `"-"` means skip.
4. An empty name falls back to the field name; otherwise return the tag name.

## Solution

```go
import (
	"reflect"
	"strings"
)

// JSONName returns the name encoding/json would write for f, and whether
// the field is written at all.
//
// An empty name in the tag means "use the field name". A tag of "-" means
// skip. Options after the first comma are ignored here.
//
// Examples:
//
// 	tag `json:"id,omitempty"` => "id", true
func JSONName(f reflect.StructField) (string, bool) {
	if !f.IsExported() {
		return "", false
	}
	tag, ok := f.Tag.Lookup("json")
	if !ok {
		return f.Name, true
	}
	name, _, _ := strings.Cut(tag, ",")
	if name == "-" && tag == "-" {
		return "", false
	}
	if name == "" {
		return f.Name, true
	}
	return name, true
}
```

## Walkthrough

Checking `name == "-" && tag == "-"` is what separates the skip marker from the `"-,"` form, whose name is also `-` but whose tag is not.

## Pitfalls

- Using `Tag.Get`, which returns `""` for both an absent tag and `json:",omitempty"`.
- Splitting on every comma with `strings.Split`, which allocates for a job `Cut` does without.
- Forgetting the unexported check, which reports names for fields the encoder never writes.
