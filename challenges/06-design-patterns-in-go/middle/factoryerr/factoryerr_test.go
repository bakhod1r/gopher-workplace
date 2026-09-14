package factoryerr

import (
	"errors"
	"strings"
	"testing"
)

func TestNewMemory(t *testing.T) {
	s, err := New(Config{Kind: "memory", Capacity: 2})
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	if s.Kind() != "memory" {
		t.Errorf("Kind = %q, want \"memory\"", s.Kind())
	}
	if err := s.Put("a", "1"); err != nil {
		t.Fatalf("Put error = %v", err)
	}
	if v, ok := s.Get("a"); !ok || v != "1" {
		t.Errorf("Get = %q, %v, want \"1\", true", v, ok)
	}
}

func TestMemoryCapacity(t *testing.T) {
	s, _ := New(Config{Kind: "memory", Capacity: 1})
	if err := s.Put("a", "1"); err != nil {
		t.Fatalf("Put error = %v", err)
	}
	if err := s.Put("b", "2"); !errors.Is(err, ErrFull) {
		t.Errorf("error = %v, want ErrFull", err)
	}
	if err := s.Put("a", "overwrite"); err != nil {
		t.Errorf("overwriting an existing key = %v, want nil", err)
	}
}

func TestNewNull(t *testing.T) {
	s, err := New(Config{Kind: "null", Capacity: 0, Path: "ignored"})
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	if s.Kind() != "null" {
		t.Errorf("Kind = %q, want \"null\"", s.Kind())
	}
	if _, ok := s.Get("a"); ok {
		t.Error("null store remembered something")
	}
}

func TestUnknownKind(t *testing.T) {
	s, err := New(Config{Kind: "sqlite"})
	if s != nil {
		t.Errorf("store = %v, want nil on failure", s)
	}
	if !errors.Is(err, ErrUnknownKind) {
		t.Fatalf("error = %v, want it to match ErrUnknownKind", err)
	}

	var uke *UnknownKindError
	if !errors.As(err, &uke) {
		t.Fatalf("error = %v, want an *UnknownKindError", err)
	}
	if uke.Kind != "sqlite" {
		t.Errorf("Kind = %q, want \"sqlite\"", uke.Kind)
	}
	if !strings.Contains(err.Error(), "sqlite") {
		t.Errorf("message = %q, want it to name the kind", err.Error())
	}
}

func TestEmptyKind(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrUnknownKind) {
		t.Errorf("error = %v, want ErrUnknownKind", err)
	}
}

func TestBadConfig(t *testing.T) {
	for _, cfg := range []Config{
		{Kind: "memory"},
		{Kind: "memory", Capacity: -1},
	} {
		s, err := New(cfg)
		if s != nil {
			t.Errorf("store = %v, want nil", s)
		}
		if !errors.Is(err, ErrBadConfig) {
			t.Errorf("cfg %+v: error = %v, want ErrBadConfig", cfg, err)
		}
		if errors.Is(err, ErrUnknownKind) {
			t.Errorf("cfg %+v: error also matches ErrUnknownKind, want only ErrBadConfig", cfg)
		}
	}
}

func TestNewDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("New panicked: %v", r)
		}
	}()
	_, _ = New(Config{Kind: "nope"})
	_, _ = New(Config{Kind: "memory", Capacity: 0})
}

func TestStoresAreIndependent(t *testing.T) {
	a, _ := New(Config{Kind: "memory", Capacity: 4})
	b, _ := New(Config{Kind: "memory", Capacity: 4})
	_ = a.Put("k", "from-a")
	if _, ok := b.Get("k"); ok {
		t.Error("two stores share state; the factory must build a fresh one per call")
	}
}

func TestMustNew(t *testing.T) {
	s := MustNew(Config{Kind: "memory", Capacity: 1})
	if s == nil || s.Kind() != "memory" {
		t.Errorf("MustNew = %v, want a memory store", s)
	}
}

func TestMustNewPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustNew did not panic on a bad config")
		}
	}()
	_ = MustNew(Config{Kind: "sqlite"})
}
