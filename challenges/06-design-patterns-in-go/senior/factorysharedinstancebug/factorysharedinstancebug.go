// Package factorysharedinstancebug — Gopher Workplace challenge.
package factorysharedinstancebug

// Session is what the factory produces. Each caller gets its own.
type Session struct {
	User  string
	Items []string
}

// Add appends an item to the session's cart.
func (s *Session) Add(item string) {
	s.Items = append(s.Items, item)
}

// Len reports how many items the session holds.
func (s *Session) Len() int { return len(s.Items) }

// scratch is the session the factory fills in before handing it out.
var scratch = &Session{}

// NewSession builds a session for user.
//
// Every call returns a fresh session: what one caller adds must never be visible
// to another, whatever order the calls come in.
//
// Examples:
//
//	a := NewSession("ada"); a.Add("book")
//	b := NewSession("bob")
//	b.Len() => 0
func NewSession(user string) *Session {
	// CHANGE CODE BELOW THIS LINE
	scratch.User = user
	scratch.Items = nil
	return scratch
	// CHANGE CODE ABOVE THIS LINE
}

// NewCart builds a session pre-loaded with items.
func NewCart(user string, items ...string) *Session {
	s := NewSession(user)
	for _, it := range items {
		s.Add(it)
	}
	return s
}
