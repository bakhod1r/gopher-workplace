package registrydup

import (
	"errors"
	"strings"
	"testing"
)

func ping(string) string { return "ping" }
func pong(string) string { return "pong" }

func TestRegisterStores(t *testing.T) {
	var r Registry
	if err := r.Register("ping", ping); err != nil {
		t.Fatalf("Register(\"ping\") = %v, want nil", err)
	}
	h, ok := r.Lookup("ping")
	if !ok {
		t.Fatal("Lookup(\"ping\") = _, false, want true")
	}
	if got := h("x"); got != "ping" {
		t.Errorf("handler returned %q, want \"ping\"", got)
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	var r Registry
	if err := r.Register("ping", ping); err != nil {
		t.Fatalf("first Register = %v, want nil", err)
	}

	err := r.Register("ping", pong)
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("second Register = %v, want an error wrapping ErrDuplicate", err)
	}
	if !strings.Contains(err.Error(), "ping") {
		t.Errorf("error %q does not mention the offending name %q", err, "ping")
	}

	h, _ := r.Lookup("ping")
	if got := h("x"); got != "ping" {
		t.Errorf("handler returned %q, want \"ping\": a refused registration must not overwrite", got)
	}
	if r.Len() != 1 {
		t.Errorf("Len = %d, want 1", r.Len())
	}
}

func TestRegisterRejectsEmptyName(t *testing.T) {
	var r Registry
	err := r.Register("", ping)
	if !errors.Is(err, ErrEmptyName) {
		t.Fatalf("Register(\"\") = %v, want an error wrapping ErrEmptyName", err)
	}
	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0: a rejected registration must store nothing", r.Len())
	}
}

func TestRegisterRejectsNilHandler(t *testing.T) {
	var r Registry
	err := r.Register("ping", nil)
	if !errors.Is(err, ErrNilHandler) {
		t.Fatalf("Register(\"ping\", nil) = %v, want an error wrapping ErrNilHandler", err)
	}
	if !strings.Contains(err.Error(), "ping") {
		t.Errorf("error %q does not mention the offending name %q", err, "ping")
	}
	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0", r.Len())
	}
	if err := r.Register("ping", ping); err != nil {
		t.Errorf("Register after a rejected nil handler = %v, want nil: the name must still be free", err)
	}
}

func TestEmptyNameCheckedBeforeDuplicate(t *testing.T) {
	var r Registry
	err := r.Register("", nil)
	if !errors.Is(err, ErrEmptyName) {
		t.Errorf("Register(\"\", nil) = %v, want ErrEmptyName: the name is validated first", err)
	}
}

func TestDistinctNamesCoexist(t *testing.T) {
	var r Registry
	if err := r.Register("ping", ping); err != nil {
		t.Fatalf("Register(\"ping\") = %v", err)
	}
	if err := r.Register("pong", pong); err != nil {
		t.Fatalf("Register(\"pong\") = %v", err)
	}
	if r.Len() != 2 {
		t.Errorf("Len = %d, want 2", r.Len())
	}
}

func TestMustRegisterOK(t *testing.T) {
	var r Registry
	r.MustRegister("ping", ping)
	if _, ok := r.Lookup("ping"); !ok {
		t.Error("MustRegister did not register the handler")
	}
}

func TestMustRegisterPanicsOnDuplicate(t *testing.T) {
	var r Registry
	r.MustRegister("ping", ping)

	defer func() {
		v := recover()
		if v == nil {
			t.Fatal("MustRegister of a duplicate did not panic")
		}
		err, ok := v.(error)
		if !ok {
			t.Fatalf("panicked with %T (%v), want the error from Register", v, v)
		}
		if !errors.Is(err, ErrDuplicate) {
			t.Errorf("panicked with %v, want an error wrapping ErrDuplicate", err)
		}
	}()

	r.MustRegister("ping", pong)
}

func TestRegistriesAreIndependent(t *testing.T) {
	var a, b Registry
	if err := a.Register("ping", ping); err != nil {
		t.Fatalf("Register = %v", err)
	}
	if err := b.Register("ping", pong); err != nil {
		t.Errorf("Register on a second Registry = %v, want nil: registries must not share storage", err)
	}
}
