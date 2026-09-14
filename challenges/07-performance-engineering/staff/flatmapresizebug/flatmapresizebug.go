// Package flatmapresizebug — Gopher Workplace challenge.
package flatmapresizebug

// initialSlots is the starting table size; it is a power of two so the
// modulus reduction is cheap.
const initialSlots = 8

type slot struct {
	key  string
	val  int64
	used bool
}

// FlatMap is an open-addressed, linear-probing counter table. Every entry
// lives directly in one flat slice of slots, so a lookup is one hash and a
// short walk with no pointer chasing. A slot's home position is
// hash(key) % len(slots), which means the position of every key changes when
// the table is resized.
type FlatMap struct {
	slots []slot
	n     int
}

// NewFlatMap returns an empty table.
//
// Examples:
//
//	NewFlatMap().Len() => 0
func NewFlatMap() *FlatMap {
	return &FlatMap{slots: make([]slot, initialSlots)}
}

// hash is FNV-1a over the key.
func hash(key string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= 1099511628211
	}
	return h
}

// Add credits delta to key, inserting it if the table does not hold it yet.
//
// Examples:
//
//	m := NewFlatMap(); m.Add("a", 3); m.Get("a") => 3, true
//	m := NewFlatMap(); m.Add("a", 3); m.Add("a", 4); m.Get("a") => 7, true
func (m *FlatMap) Add(key string, delta int64) {
	if (m.n+1)*4 >= len(m.slots)*3 {
		m.grow()
	}
	m.insert(key, delta)
}

// insert places or updates one key in the current slot table.
func (m *FlatMap) insert(key string, delta int64) {
	i := int(hash(key) % uint64(len(m.slots)))
	for m.slots[i].used {
		if m.slots[i].key == key {
			m.slots[i].val += delta
			return
		}
		i = (i + 1) % len(m.slots)
	}
	m.slots[i] = slot{key: key, val: delta, used: true}
	m.n++
}

// grow doubles the table. Every surviving key has to end up where the larger
// table's modulus says it belongs.
func (m *FlatMap) grow() {
	old := m.slots
	m.slots = make([]slot, len(old)*2)
	m.n = 0
	// CHANGE CODE BELOW THIS LINE
	copy(m.slots, old)
	for i := range old {
		if old[i].used {
			m.n++
		}
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Get returns the value stored for key.
//
// Examples:
//
//	NewFlatMap().Get("missing") => 0, false
func (m *FlatMap) Get(key string) (int64, bool) {
	i := int(hash(key) % uint64(len(m.slots)))
	for m.slots[i].used {
		if m.slots[i].key == key {
			return m.slots[i].val, true
		}
		i = (i + 1) % len(m.slots)
	}
	return 0, false
}

// Len is the number of distinct keys in the table.
//
// Examples:
//
//	m := NewFlatMap(); m.Add("a", 1); m.Len() => 1
func (m *FlatMap) Len() int { return m.n }

// Sum totals every value in the table.
//
// Examples:
//
//	m := NewFlatMap(); m.Add("a", 2); m.Add("b", 3); m.Sum() => 5
func (m *FlatMap) Sum() int64 {
	var total int64
	for i := range m.slots {
		if m.slots[i].used {
			total += m.slots[i].val
		}
	}
	return total
}
