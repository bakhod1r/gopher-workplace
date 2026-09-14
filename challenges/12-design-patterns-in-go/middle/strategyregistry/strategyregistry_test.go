package strategyregistry

import (
	"bytes"
	"errors"
	"slices"
	"testing"
)

func upper(data []byte) []byte { return bytes.ToUpper(data) }
func none(data []byte) []byte  { return data }

func TestRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("upper", upper); err != nil {
		t.Fatalf("Register error = %v, want nil", err)
	}
	got, err := r.Get("upper")
	if err != nil {
		t.Fatalf("Get error = %v, want nil", err)
	}
	if string(got([]byte("hi"))) != "HI" {
		t.Error("Get returned the wrong strategy")
	}
}

func TestGetUnknown(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Get("nope"); !errors.Is(err, ErrUnknownStrategy) {
		t.Errorf("error = %v, want ErrUnknownStrategy", err)
	}
}

func TestRegisterRejects(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("", upper); !errors.Is(err, ErrEmptyName) {
		t.Errorf("error = %v, want ErrEmptyName", err)
	}
	if err := r.Register("nil", nil); !errors.Is(err, ErrNilStrategy) {
		t.Errorf("error = %v, want ErrNilStrategy", err)
	}
	if names := r.Names(); len(names) != 0 {
		t.Errorf("Names() = %v, want none after rejected registrations", names)
	}
}

func TestDuplicateKeepsTheFirst(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("c", upper); err != nil {
		t.Fatalf("Register error = %v", err)
	}
	if err := r.Register("c", none); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("error = %v, want ErrDuplicate", err)
	}
	got, _ := r.Apply("c", []byte("hi"))
	if string(got) != "HI" {
		t.Errorf("Apply = %q, want \"HI\": the first registration must survive", got)
	}
}

func TestNamesSorted(t *testing.T) {
	r := NewRegistry()
	for _, n := range []string{"zstd", "gzip", "none"} {
		if err := r.Register(n, none); err != nil {
			t.Fatalf("Register(%q) error = %v", n, err)
		}
	}
	if got := r.Names(); !slices.Equal(got, []string{"gzip", "none", "zstd"}) {
		t.Errorf("Names() = %v, want [gzip none zstd]", got)
	}
}

func TestNamesEmpty(t *testing.T) {
	if got := NewRegistry().Names(); len(got) != 0 {
		t.Errorf("Names() = %v, want empty", got)
	}
}

func TestApply(t *testing.T) {
	r := NewRegistry()
	_ = r.Register("upper", upper)
	got, err := r.Apply("upper", []byte("hi"))
	if err != nil || string(got) != "HI" {
		t.Errorf("Apply = %q, %v, want \"HI\", nil", got, err)
	}
}

func TestApplyUnknown(t *testing.T) {
	got, err := NewRegistry().Apply("nope", []byte("hi"))
	if !errors.Is(err, ErrUnknownStrategy) {
		t.Errorf("error = %v, want ErrUnknownStrategy", err)
	}
	if got != nil {
		t.Errorf("data = %q, want nil on failure", got)
	}
}

func TestRegistriesAreIndependent(t *testing.T) {
	a, b := NewRegistry(), NewRegistry()
	_ = a.Register("upper", upper)
	if _, err := b.Get("upper"); !errors.Is(err, ErrUnknownStrategy) {
		t.Error("a registration leaked into another registry")
	}
}
