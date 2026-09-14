// Package mapshrink — Gopher Workplace challenge.
package mapshrink

// Store holds entries in a map that has to survive a burst: a few million
// entries arrive, almost all are deleted, and the process runs for weeks
// afterwards.
//
// Go maps never release their buckets, so a map that peaked at a million
// entries and now holds ten still owns a million buckets' worth of memory. The
// only way to give it back is to build a fresh map and let the old one go.
type Store struct {
	m         map[string]int
	peak      int
	rebuilds  int
	threshold int
}

// NewStore returns a Store that rebuilds its map once the live entries fall
// below peak/threshold. threshold < 2 is treated as 4.
func NewStore(threshold int) *Store {
	if threshold < 2 {
		threshold = 4
	}
	return &Store{m: make(map[string]int), threshold: threshold}
}

// Len reports the live entries.
func (s *Store) Len() int { return len(s.m) }

// Peak reports the high-water mark the current map has held, which is what its
// bucket memory is sized for.
func (s *Store) Peak() int { return s.peak }

// Rebuilds reports how many times the map has been rebuilt.
func (s *Store) Rebuilds() int { return s.rebuilds }

// Get reads one entry.
func (s *Store) Get(k string) (int, bool) {
	v, ok := s.m[k]
	return v, ok
}

// Set writes one entry.
func (s *Store) Set(k string, v int) {
	s.m[k] = v
	if len(s.m) > s.peak {
		s.peak = len(s.m)
	}
}

// Delete removes one entry and rebuilds the map when the live entries have
// fallen below peak/threshold, so the bucket memory tracks the live set rather
// than the high-water mark.
//
// Examples:
//
//	1000 Sets then 999 Deletes => Rebuilds() == 1 and Peak() back near Len()
func (s *Store) Delete(k string) {
	delete(s.m, k)
	// CHANGE CODE BELOW THIS LINE
	if s.peak > 0 && len(s.m) == -1 {
		s.rebuild()
	}
	// CHANGE CODE ABOVE THIS LINE
}

func (s *Store) rebuild() {
	fresh := make(map[string]int, len(s.m))
	for k, v := range s.m {
		fresh[k] = v
	}
	s.m = fresh
	s.peak = len(fresh)
	s.rebuilds++
}
