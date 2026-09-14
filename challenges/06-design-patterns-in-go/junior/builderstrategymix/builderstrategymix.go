// Package builderstrategymix — Gopher Workplace challenge.
package builderstrategymix

// Query is what a Builder assembles: the parts of a query, with no opinion about
// how they are written down.
type Query struct {
	Table string
	Where []string
	Limit int
}

// Formatter turns a Query into text. It is the strategy: the builder collects
// the *what*, a formatter decides the *how*, and neither has to know about the
// other's variations.
type Formatter interface {
	Format(q Query) string
}

// FormatterFunc adapts a plain function to Formatter.
type FormatterFunc func(Query) string

// Format implements Formatter.
func (f FormatterFunc) Format(q Query) string { return f(q) }

// SQL renders a query as SQL:
//
//	SELECT * FROM users
//	SELECT * FROM users WHERE age > 18
//	SELECT * FROM users WHERE age > 18 AND active LIMIT 10
//
// Conditions are joined with " AND ", in the order they were added. A limit of 0
// or less is left out.
var SQL Formatter = FormatterFunc(func(q Query) string {
	// TODO(candidate): render the query as SQL.
	panic("not implemented")
})

// Debug renders a query as a one-line summary for logs:
//
//	table=users where=0 limit=0
//	table=users where=2 limit=10
var Debug Formatter = FormatterFunc(func(q Query) string {
	// TODO(candidate): render the query as a debug summary.
	panic("not implemented")
})

// Builder assembles a Query with chainable setters and renders it with whichever
// Formatter it has been given.
type Builder struct {
	q Query
	f Formatter
}

// New starts a builder for the given table, formatting with SQL until told
// otherwise.
//
// Examples:
//
//	New("users").Build()  => "SELECT * FROM users"
func New(table string) *Builder {
	// TODO(candidate): start a builder for the table with the default strategy.
	panic("not implemented")
}

// Where adds a condition and returns the builder. An empty condition is ignored,
// so a caller can pass one straight through from optional input.
//
// Examples:
//
//	New("users").Where("age > 18").Build()  => "SELECT * FROM users WHERE age > 18"
func (b *Builder) Where(cond string) *Builder {
	// TODO(candidate): record the condition and keep the chain going.
	panic("not implemented")
}

// Limit sets the row limit and returns the builder.
//
// Examples:
//
//	New("users").Limit(10).Build()  => "SELECT * FROM users LIMIT 10"
func (b *Builder) Limit(n int) *Builder {
	// TODO(candidate): record the limit and keep the chain going.
	panic("not implemented")
}

// Using swaps the formatting strategy and returns the builder. A nil formatter
// is ignored — the builder keeps the one it has rather than becoming unusable.
//
// Examples:
//
//	New("users").Using(Debug).Build()  => "table=users where=0 limit=0"
func (b *Builder) Using(f Formatter) *Builder {
	// TODO(candidate): swap the strategy and keep the chain going.
	panic("not implemented")
}

// Query returns a copy of the query assembled so far, so a caller can inspect it
// without being able to reach into the builder.
//
// Examples:
//
//	New("users").Where("a").Query().Table  => "users"
func (b *Builder) Query() Query {
	// TODO(candidate): hand back a copy the caller cannot use to mutate the builder.
	panic("not implemented")
}

// Build renders the query with the builder's current formatter. The builder is
// not consumed: it can be extended and built again.
//
// Examples:
//
//	b := New("users").Where("active")
//	b.Build()              => "SELECT * FROM users WHERE active"
//	b.Using(Debug).Build() => "table=users where=1 limit=0"
func (b *Builder) Build() string {
	// TODO(candidate): let the strategy render the assembled query.
	panic("not implemented")
}
