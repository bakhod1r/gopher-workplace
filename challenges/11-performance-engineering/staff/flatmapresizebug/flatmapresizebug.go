// Package flatmapresizebug — Gopher Workplace challenge.
package flatmapresizebug

// Map is a flat, open-addressed symbol table: one array of keys, one of
// values, one occupancy bitmap, linear probing on collision. The profiler uses
// it on the hot path because it has no per-entry allocation and no pointer
// chasing.
type Map struct {
	keys []string
	vals []int64
	used []bool
	n    int
}

// New returns a Map with at least slots slots, rounded up to a power of two,
// never fewer than eight.
func New(slots int) *Map {
	size := 8
	for size < slots {
		size *= 2
	}
	return &Map{
		keys: make([]string, size),
		vals: make([]int64, size),
		used: make([]bool, size),
	}
}

func hash(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// slot returns the index k occupies, or the first free index on its probe
// path. The table is never full, so the walk always terminates.
func (m *Map) slot(k string) int {
	i := int(hash(k) & uint64(len(m.used)-1))
	for m.used[i] && m.keys[i] != k {
		i++
		if i == len(m.used) {
			i = 0
		}
	}
	return i
}

// Put stores v under k, growing the table before the load factor passes 3/4.
func (m *Map) Put(k string, v int64) {
	if (m.n+1)*4 >= len(m.used)*3 {
		m.grow()
	}
	i := m.slot(k)
	if !m.used[i] {
		m.used[i] = true
		m.keys[i] = k
		m.n++
	}
	m.vals[i] = v
}

// Get returns the value stored under k.
//
// Examples:
//
//	m := New(8); m.Put("a", 1); m.Get("a") => 1, true
//	New(8).Get("a")                        => 0, false
func (m *Map) Get(k string) (int64, bool) {
	i := m.slot(k)
	if !m.used[i] {
		return 0, false
	}
	return m.vals[i], true
}

// Len reports how many keys the table holds.
func (m *Map) Len() int { return m.n }

// Slots reports the table's current capacity in slots.
func (m *Map) Slots() int { return len(m.used) }

// grow doubles the table. Every key's home slot is derived from its hash and
// the table size, so a key's position in the old table says nothing about
// where it belongs in the new one: growing has to place each entry again.
func (m *Map) grow() {
	oldKeys, oldVals, oldUsed := m.keys, m.vals, m.used
	size := len(oldUsed) * 2
	m.keys = make([]string, size)
	m.vals = make([]int64, size)
	m.used = make([]bool, size)
	m.n = 0
	// CHANGE CODE BELOW THIS LINE
	copy(m.keys, oldKeys)
	copy(m.vals, oldVals)
	copy(m.used, oldUsed)
	for _, u := range oldUsed {
		if u {
			m.n++
		}
	}
	// CHANGE CODE ABOVE THIS LINE
}
