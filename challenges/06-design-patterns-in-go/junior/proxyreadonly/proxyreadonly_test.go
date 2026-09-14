package proxyreadonly

import (
	"errors"
	"testing"
)

func seeded() *MapStore {
	s := NewMapStore()
	s.Set("a", "1")
	s.Set("b", "2")
	return s
}

func TestGetForwards(t *testing.T) {
	p := NewReadOnly(seeded())
	got, ok := p.Get("a")
	if got != "1" || !ok {
		t.Errorf("Get(\"a\") = %q, %v, want \"1\", true", got, ok)
	}
}

func TestGetMissingKey(t *testing.T) {
	p := NewReadOnly(seeded())
	got, ok := p.Get("missing")
	if got != "" || ok {
		t.Errorf("Get(\"missing\") = %q, %v, want \"\", false", got, ok)
	}
}

func TestSetIsRefused(t *testing.T) {
	p := NewReadOnly(seeded())
	if err := p.Set("a", "9"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Set = %v, want ErrReadOnly", err)
	}
	if err := p.Set("brand-new", "9"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Set of a new key = %v, want ErrReadOnly", err)
	}
}

func TestDeleteIsRefused(t *testing.T) {
	p := NewReadOnly(seeded())
	if err := p.Delete("a"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Delete = %v, want ErrReadOnly", err)
	}
	if err := p.Delete("absent"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Delete of an absent key = %v, want ErrReadOnly", err)
	}
}

func TestSubjectIsUntouchedByRefusedWrites(t *testing.T) {
	s := seeded()
	p := NewReadOnly(s)

	p.Set("a", "9")
	p.Set("c", "3")
	p.Delete("b")

	if v, ok := s.Get("a"); v != "1" || !ok {
		t.Errorf("subject a = %q, %v, want \"1\", true: a refused Set must not write", v, ok)
	}
	if v, ok := s.Get("b"); v != "2" || !ok {
		t.Errorf("subject b = %q, %v, want \"2\", true: a refused Delete must not remove", v, ok)
	}
	if _, ok := s.Get("c"); ok {
		t.Error("subject gained key c: a refused Set must not reach the subject")
	}
}

func TestWritesThroughTheSubjectAreStillVisible(t *testing.T) {
	s := seeded()
	p := NewReadOnly(s)

	s.Set("a", "updated")
	if got, _ := p.Get("a"); got != "updated" {
		t.Errorf("Get(\"a\") = %q, want %q: the proxy reads the live subject, it does not copy it", got, "updated")
	}
}

func TestProxySatisfiesStore(t *testing.T) {
	var st Store = NewReadOnly(seeded())
	if _, ok := st.Get("b"); !ok {
		t.Error("through the Store interface, Get(\"b\") reported missing, want present")
	}
	if err := st.Set("b", "x"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("through the Store interface, Set = %v, want ErrReadOnly", err)
	}
}
