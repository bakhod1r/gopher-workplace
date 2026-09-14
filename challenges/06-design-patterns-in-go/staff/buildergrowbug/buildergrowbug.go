// Package buildergrowbug — Gopher Workplace challenge.
package buildergrowbug

// Doc accumulates lines and renders them as one document.
//
// Docs are rendered on the response path with tens of thousands of lines, so
// Render must stay linear in the output size: a small, constant number of
// allocations regardless of how many lines were added.
type Doc struct {
	lines []string
	size  int // total bytes the rendered document will occupy
}

// NewDoc returns an empty document builder.
func NewDoc() *Doc { return &Doc{} }

// Line appends one line. The rendered document terminates every line with "\n".
func (d *Doc) Line(s string) *Doc {
	d.lines = append(d.lines, s)
	d.size += len(s) + 1
	return d
}

// Len reports how many bytes Render will produce.
func (d *Doc) Len() int { return d.size }

// Render returns the document: every line in order, each followed by "\n".
//
// Examples:
//
//	NewDoc().Render()                     => ""
//	NewDoc().Line("a").Render()           => "a\n"
//	NewDoc().Line("a").Line("b").Render() => "a\nb\n"
func (d *Doc) Render() string {
	// CHANGE CODE BELOW THIS LINE
	out := ""
	for _, l := range d.lines {
		out += l + "\n"
	}
	return out
	// CHANGE CODE ABOVE THIS LINE
}
