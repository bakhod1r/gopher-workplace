package flatmapresizebug

import (
	"strconv"
	"testing"
)

func TestBelowTheResizeThreshold(t *testing.T) {
	m := NewFlatMap()
	for i := 0; i < 5; i++ {
		m.Add("k"+strconv.Itoa(i), int64(i))
	}
	for i := 0; i < 5; i++ {
		got, ok := m.Get("k" + strconv.Itoa(i))
		if !ok || got != int64(i) {
			t.Errorf("Get(k%d) = %d, %v, want %d, true", i, got, ok, i)
		}
	}
	if m.Len() != 5 {
		t.Errorf("Len = %d, want 5", m.Len())
	}
}

func TestRepeatedKeyAccumulates(t *testing.T) {
	m := NewFlatMap()
	m.Add("hot", 3)
	m.Add("hot", 4)
	if got, ok := m.Get("hot"); !ok || got != 7 {
		t.Errorf("Get(hot) = %d, %v, want 7, true", got, ok)
	}
}

func TestKeysSurviveTheFirstResize(t *testing.T) {
	m := NewFlatMap()
	const n = 20
	for i := 0; i < n; i++ {
		m.Add("k"+strconv.Itoa(i), int64(i))
	}
	for i := 0; i < n; i++ {
		if got, ok := m.Get("k" + strconv.Itoa(i)); !ok || got != int64(i) {
			t.Errorf("Get(k%d) = %d, %v, want %d, true — the key was not moved to its slot in the larger table", i, got, ok, i)
		}
	}
}

func TestNoDuplicateKeysAfterResize(t *testing.T) {
	m := NewFlatMap()
	const n = 50
	for round := 0; round < 3; round++ {
		for i := 0; i < n; i++ {
			m.Add("k"+strconv.Itoa(i), 1)
		}
	}
	if m.Len() != n {
		t.Errorf("Len = %d, want %d — resized keys were re-inserted as new entries", m.Len(), n)
	}
	if m.Sum() != int64(3*n) {
		t.Errorf("Sum = %d, want %d", m.Sum(), 3*n)
	}
}

func TestScaleToOneHundredThousandKeys(t *testing.T) {
	m := NewFlatMap()
	const n = 100000
	for i := 0; i < n; i++ {
		m.Add("frame"+strconv.Itoa(i), int64(i%7))
	}
	if m.Len() != n {
		t.Fatalf("Len = %d, want %d — the table lost or duplicated keys across its resizes", m.Len(), n)
	}
	missing := 0
	for i := 0; i < n; i++ {
		if got, ok := m.Get("frame" + strconv.Itoa(i)); !ok || got != int64(i%7) {
			missing++
		}
	}
	if missing != 0 {
		t.Errorf("%d of %d keys were unreachable after resizing", missing, n)
	}
}

func TestMissingKey(t *testing.T) {
	m := NewFlatMap()
	m.Add("a", 1)
	if _, ok := m.Get("b"); ok {
		t.Errorf("Get(b) reported found on an empty slot")
	}
}
