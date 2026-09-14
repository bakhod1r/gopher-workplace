// Package builderpath — Gopher Workplace challenge.
package builderpath

// Path builds a URL path out of segments, one call at a time.
type Path struct {
	segments []string
}

// NewPath returns an empty builder.
func NewPath() *Path {
	// TODO(candidate): return a fresh builder.
	panic("not implemented")
}

// Add records one or more segments and returns the builder for chaining.
//
// Segments are stored as given; all normalising happens in Build.
func (p *Path) Add(segments ...string) *Path {
	// TODO(candidate): record the segments and return p for chaining.
	panic("not implemented")
}

// Build renders the path.
//
// Rules:
//   - the result always starts with "/" and never ends with one;
//   - each segment contributes its content with any surrounding "/" stripped;
//   - segments that are empty (or only slashes) are skipped entirely;
//   - a builder with nothing to render produces "/".
//
// Examples:
//
//	NewPath().Build()                          => "/"
//	NewPath().Add("api").Add("v1").Build()     => "/api/v1"
//	NewPath().Add("/api/", "//v1//").Build()   => "/api/v1"
func (p *Path) Build() string {
	// TODO(candidate): trim, skip the empties, then join.
	panic("not implemented")
}
