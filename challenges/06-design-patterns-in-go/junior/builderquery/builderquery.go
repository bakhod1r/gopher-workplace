// Package builderquery — Gopher Workplace challenge.
package builderquery

// Query builds a SELECT statement one clause at a time.
//
// The zero Query is ready to use.
type Query struct {
	table   string
	columns []string
	where   []string
	limit   int
}

// NewQuery returns an empty builder.
func NewQuery() *Query {
	// TODO(candidate): return a fresh builder.
	panic("not implemented")
}

// Select adds columns to the projection. Calling it twice appends.
func (q *Query) Select(columns ...string) *Query {
	// TODO(candidate): record the columns and return q for chaining.
	panic("not implemented")
}

// From sets the table. The last call wins.
func (q *Query) From(table string) *Query {
	// TODO(candidate): record the table and return q for chaining.
	panic("not implemented")
}

// Where adds one condition. Conditions are joined with " AND " in call order.
func (q *Query) Where(condition string) *Query {
	// TODO(candidate): record the condition and return q for chaining.
	panic("not implemented")
}

// Limit sets a row limit. A limit of 0 or less means "no limit".
func (q *Query) Limit(n int) *Query {
	// TODO(candidate): record the limit and return q for chaining.
	panic("not implemented")
}

// Build renders the statement.
//
// Shape: "SELECT <cols> FROM <table>[ WHERE <a> AND <b>][ LIMIT <n>]".
// With no columns selected, the projection is "*". With no table set, Build
// returns "".
//
// Examples:
//
//	NewQuery().From("users").Build()
//	  => "SELECT * FROM users"
//	NewQuery().Select("id", "name").From("users").Build()
//	  => "SELECT id, name FROM users"
//	NewQuery().From("users").Where("age > 18").Where("active").Limit(10).Build()
//	  => "SELECT * FROM users WHERE age > 18 AND active LIMIT 10"
func (q *Query) Build() string {
	// TODO(candidate): render the clauses that are set, in order.
	panic("not implemented")
}
