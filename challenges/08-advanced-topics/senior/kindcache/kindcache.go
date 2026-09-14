// Package kindcache — Gopher Workplace challenge.
package kindcache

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
//	Fields(Point{}) => []string{"X", "Y"}
func Fields(v any) []string {
	panic("not implemented")
}
