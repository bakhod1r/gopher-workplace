package cachestalebug

import (
	"reflect"
	"testing"
)

func TestPutAndGet(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Errorf("Get(a) = %d, %v, want 1, true", v, ok)
	}
}

func TestEvictedKeyIsGone(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	if _, ok := c.Get("a"); ok {
		t.Error("Get(a) reported a hit, want a miss — the evicted key was left in the map")
	}
}

func TestLenStaysBounded(t *testing.T) {
	c := New(2)
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		c.Put(k, 1)
	}
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2 — the cache is not bounded", c.Len())
	}
}

func TestKeysAndMapAgree(t *testing.T) {
	c := New(3)
	for _, k := range []string{"a", "b", "c", "d"} {
		c.Put(k, 1)
	}
	keys := c.Keys()
	if !reflect.DeepEqual(keys, []string{"b", "c", "d"}) {
		t.Errorf("Keys = %v, want [b c d]", keys)
	}
	if c.Len() != len(keys) {
		t.Errorf("Len = %d but Keys has %d entries; the map and the order list disagree", c.Len(), len(keys))
	}
}

func TestOverwriteDoesNotEvict(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("a", 9)
	if v, ok := c.Get("a"); !ok || v != 9 {
		t.Errorf("Get(a) = %d, %v, want 9, true", v, ok)
	}
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
}

func TestLimitOne(t *testing.T) {
	c := New(1)
	c.Put("a", 1)
	c.Put("b", 2)
	if _, ok := c.Get("a"); ok {
		t.Error("Get(a) reported a hit, want a miss")
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Errorf("Get(b) = %d, %v, want 2, true", v, ok)
	}
}
