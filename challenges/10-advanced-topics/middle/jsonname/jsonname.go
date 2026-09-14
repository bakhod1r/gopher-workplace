// Package jsonname — Gopher Workplace challenge.
package jsonname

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
//	tag `json:"id,omitempty"` => "id", true
func JSONName(f reflect.StructField) (string, bool) {
	panic("not implemented")
}
