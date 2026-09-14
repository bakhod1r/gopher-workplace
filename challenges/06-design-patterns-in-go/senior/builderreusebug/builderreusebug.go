// Package builderreusebug — Gopher Workplace challenge.
package builderreusebug

// Report is the built product.
type Report struct {
	Title   string
	Columns []string
	Filters []string
	Limit   int
}

// Builder accumulates a Report and is reused across builds: callers Build one
// report, Reset, and configure the next.
type Builder struct {
	title   string
	columns []string
	filters []string
	limit   int
}

// NewBuilder returns an empty builder.
func NewBuilder() *Builder { return &Builder{} }

// Title sets the report title.
func (b *Builder) Title(t string) *Builder {
	b.title = t
	return b
}

// Column adds one column.
func (b *Builder) Column(c string) *Builder {
	b.columns = append(b.columns, c)
	return b
}

// Filter adds one filter.
func (b *Builder) Filter(f string) *Builder {
	b.filters = append(b.filters, f)
	return b
}

// Limit sets the row limit.
func (b *Builder) Limit(n int) *Builder {
	b.limit = n
	return b
}

// Reset returns the builder to its empty state, so the next Build starts from
// nothing. After Reset the builder must be indistinguishable from NewBuilder().
func (b *Builder) Reset() *Builder {
	// CHANGE CODE BELOW THIS LINE
	b.title = ""
	b.columns = nil
	b.filters = nil
	// CHANGE CODE ABOVE THIS LINE
	return b
}

// Build renders the accumulated report. The returned Report owns its slices.
//
// Examples:
//
//	NewBuilder().Title("t").Column("id").Build()  => Report{Title: "t", Columns: ["id"]}
//	b.Reset().Title("u").Build()                  => Report{Title: "u"}
func (b *Builder) Build() Report {
	return Report{
		Title:   b.title,
		Columns: append([]string(nil), b.columns...),
		Filters: append([]string(nil), b.filters...),
		Limit:   b.limit,
	}
}
