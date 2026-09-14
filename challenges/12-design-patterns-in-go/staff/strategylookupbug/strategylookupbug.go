// Package strategylookupbug — Gopher Workplace challenge.
package strategylookupbug

import "strings"

// Transform is the per-field strategy.
type Transform func(string) string

// Registry maps a field kind to its transform.
var Registry = map[string]Transform{
	"name":  strings.TrimSpace,
	"email": strings.ToLower,
	"code":  strings.ToUpper,
	"raw":   func(s string) string { return s },
}

// Record is one row to normalise.
type Record struct {
	Kind   string
	Fields []string
}

// Normalise applies the record's strategy to every field and returns the results.
//
// Kind arrives from a CSV header, so it is matched case-insensitively and with
// surrounding space ignored. It is fixed for the whole record. An unknown kind
// leaves the fields untouched.
//
// Normalise runs per row on the import path, with rows carrying hundreds of
// fields. Its allocation cost must not grow with the field count.
//
// Examples:
//
//	Normalise(Record{"code", []string{"ab", "cd"}})  => ["AB" "CD"]
//	Normalise(Record{" Email ", []string{"A@B.C"}})  => ["a@b.c"]
//	Normalise(Record{"nope", []string{"x"}})         => ["x"]
func Normalise(r Record) []string {
	// CHANGE CODE BELOW THIS LINE
	out := make([]string, 0, len(r.Fields))
	for _, f := range r.Fields {
		key := strings.ToLower(strings.TrimSpace(r.Kind))
		t, ok := Registry[key]
		if !ok {
			out = append(out, f)
			continue
		}
		out = append(out, t(f))
	}
	return out
	// CHANGE CODE ABOVE THIS LINE
}
