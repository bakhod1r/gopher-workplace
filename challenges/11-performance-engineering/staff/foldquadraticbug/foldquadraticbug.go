// Package foldquadraticbug — Gopher Workplace challenge.
package foldquadraticbug

import "strings"

// Render writes the collapsed-stack report: one line per row, each row trimmed
// of surrounding whitespace, newline separated, with a trailing newline.
// Captures hold hundreds of thousands of rows, so the cost must be linear in
// the total output size.
//
// Examples:
//
//	Render(["a;b 3"]) => "a;b 3\n"
func Render(rows []string) string {
	// CHANGE CODE BELOW THIS LINE
	out := ""
	for _, r := range rows {
		out += strings.TrimSpace(r) + "\n"
	}
	return out
	// CHANGE CODE ABOVE THIS LINE
}
