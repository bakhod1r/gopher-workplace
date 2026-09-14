package flatmapresizebug

import (
	"strconv"
	"testing"
	"time"
)

func TestGetMissingKey(t *testing.T) {
	if v, ok := New(8).Get("a"); ok || v != 0 {
		t.Errorf("Get = %d, %v, want 0, false", v, ok)
	}
}

func TestPutThenGetWithoutGrowing(t *testing.T) {
	m := New(64)
	m.Put("a", 1)
	m.Put("b", 2)
	if v, ok := m.Get("a"); !ok || v != 1 {
		t.Errorf("Get(a) = %d, %v, want 1, true", v, ok)
	}
	if v, ok := m.Get("b"); !ok || v != 2 {
		t.Errorf("Get(b) = %d, %v, want 2, true", v, ok)
	}
	if m.Len() != 2 {
		t.Errorf("Len = %d, want 2", m.Len())
	}
}

func TestOverwriteKeepsOneEntry(t *testing.T) {
	m := New(8)
	m.Put("a", 1)
	m.Put("a", 9)
	if v, _ := m.Get("a"); v != 9 || m.Len() != 1 {
		t.Errorf("Get(a) = %d, Len = %d, want 9 and 1", v, m.Len())
	}
}

func TestEveryKeySurvivesGrowth(t *testing.T) {
	m := New(8)
	const n = 500
	for i := 0; i < n; i++ {
		m.Put("sym"+strconv.Itoa(i), int64(i))
	}
	if m.Slots() <= 8 {
		t.Fatalf("Slots = %d, the table never grew", m.Slots())
	}
	for i := 0; i < n; i++ {
		k := "sym" + strconv.Itoa(i)
		v, ok := m.Get(k)
		if !ok || v != int64(i) {
			t.Fatalf("Get(%q) = %d, %v, want %d, true — growing the table must not lose entries", k, v, ok, i)
		}
	}
	if m.Len() != n {
		t.Errorf("Len = %d, want %d", m.Len(), n)
	}
}

func TestTableStaysSparseAtScale(t *testing.T) {
	const n = 200000
	type result struct {
		m *Map
	}
	done := make(chan result, 1)
	go func() {
		m := New(8)
		for i := 0; i < n; i++ {
			m.Put("sym"+strconv.Itoa(i), int64(i))
		}
		done <- result{m: m}
	}()
	select {
	case got := <-done:
		m := got.m
		if m.Len() != n {
			t.Fatalf("Len = %d, want %d", m.Len(), n)
		}
		if m.Slots() < n*4/3 {
			t.Errorf("Slots = %d for %d keys, want at least %d — probing degrades as the table fills", m.Slots(), n, n*4/3)
		}
		for i := 0; i < n; i += 997 {
			k := "sym" + strconv.Itoa(i)
			if v, ok := m.Get(k); !ok || v != int64(i) {
				t.Fatalf("Get(%q) = %d, %v, want %d, true", k, v, ok, i)
			}
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d inserts did not finish in 3s — probe paths must stay short", n)
	}
}

func TestGetAllocatesNothing(t *testing.T) {
	m := New(8)
	for i := 0; i < 100; i++ {
		m.Put("sym"+strconv.Itoa(i), int64(i))
	}
	if got := testing.AllocsPerRun(50, func() { m.Get("sym42") }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a flat table lookup touches no heap", got)
	}
}
