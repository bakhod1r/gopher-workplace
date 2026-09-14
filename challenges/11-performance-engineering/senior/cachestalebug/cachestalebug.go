// Package cachestalebug — Gopher Workplace challenge.
package cachestalebug

// Store holds symbol costs and caches the derived total, because the total is
// read far more often than the costs change.
type Store struct {
	costs  map[string]int64
	total  int64
	cached bool
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{costs: make(map[string]int64)}
}

// Set records a symbol's cost, replacing any previous value.
func (s *Store) Set(name string, cost int64) {
	s.costs[name] = cost
	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE
}

// Delete removes a symbol.
func (s *Store) Delete(name string) {
	delete(s.costs, name)
	s.cached = false
}

// Total returns the sum of every symbol's cost. It is computed once and
// re-used until the costs change.
//
// Examples:
//
//	Set("a",1); Total() => 1; Set("a",5); Total() => 5
func (s *Store) Total() int64 {
	if s.cached {
		return s.total
	}
	var sum int64
	for _, c := range s.costs {
		sum += c
	}
	s.total = sum
	s.cached = true
	return sum
}
