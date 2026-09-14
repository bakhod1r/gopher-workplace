// Package strategysort — Gopher Workplace challenge.
package strategysort

// Person is the record being ordered.
type Person struct {
	Name string
	Age  int
}

// Less is the ordering strategy: it reports whether a sorts before b.
type Less func(a, b Person) bool

// ByName orders by Name, ascending.
func ByName(a, b Person) bool {
	// TODO(candidate): compare names.
	panic("not implemented")
}

// ByAge orders by Age, ascending. People of the same age keep their input order.
func ByAge(a, b Person) bool {
	// TODO(candidate): compare ages.
	panic("not implemented")
}

// ByAgeDesc orders by Age, descending. People of the same age keep their input order.
func ByAgeDesc(a, b Person) bool {
	// TODO(candidate): compare ages the other way round.
	panic("not implemented")
}

// Sort returns a sorted copy of people, ordered by the given strategy.
//
// The input slice is never modified. Equal elements keep their relative input
// order. A nil strategy means ByName.
//
// Examples:
//
//	Sort([{Bo 30} {Al 25}], ByName)    => [{Al 25} {Bo 30}]
//	Sort([{Bo 30} {Al 25}], ByAge)     => [{Al 25} {Bo 30}]
//	Sort([{Bo 30} {Al 25}], ByAgeDesc) => [{Bo 30} {Al 25}]
func Sort(people []Person, less Less) []Person {
	// TODO(candidate): copy, default the strategy, sort stably.
	panic("not implemented")
}
