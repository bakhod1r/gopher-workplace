package registryregister

import "testing"

func TestZeroRegistryAcceptsRegister(t *testing.T) {
	var r Registry
	r.Register("gzip", &Plugin{Name: "gzip", Version: 1})

	got, ok := r.Lookup("gzip")
	if !ok {
		t.Fatal("Lookup(\"gzip\") = _, false, want true: the zero Registry must accept registrations")
	}
	if got.Name != "gzip" || got.Version != 1 {
		t.Errorf("plugin = %+v, want {gzip 1}", *got)
	}
}

func TestLookupMiss(t *testing.T) {
	var r Registry
	r.Register("gzip", &Plugin{Name: "gzip", Version: 1})

	got, ok := r.Lookup("brotli")
	if ok || got != nil {
		t.Errorf("Lookup(\"brotli\") = %v, %v, want nil, false", got, ok)
	}
}

func TestLookupOnEmptyRegistry(t *testing.T) {
	var r Registry
	if got, ok := r.Lookup("anything"); ok || got != nil {
		t.Errorf("Lookup on an empty Registry = %v, %v, want nil, false", got, ok)
	}
}

func TestRegisterReplaces(t *testing.T) {
	var r Registry
	r.Register("gzip", &Plugin{Name: "gzip", Version: 1})
	r.Register("gzip", &Plugin{Name: "gzip", Version: 2})

	got, ok := r.Lookup("gzip")
	if !ok {
		t.Fatal("Lookup(\"gzip\") = _, false, want true")
	}
	if got.Version != 2 {
		t.Errorf("Version = %d, want 2: re-registering a name replaces the entry", got.Version)
	}
	if r.Len() != 1 {
		t.Errorf("Len = %d, want 1: re-registering must not add a second entry", r.Len())
	}
}

func TestLen(t *testing.T) {
	var r Registry
	if r.Len() != 0 {
		t.Errorf("Len on the zero Registry = %d, want 0", r.Len())
	}
	r.Register("gzip", &Plugin{Name: "gzip", Version: 1})
	r.Register("zstd", &Plugin{Name: "zstd", Version: 1})
	if r.Len() != 2 {
		t.Errorf("Len = %d, want 2", r.Len())
	}
}

func TestRegisterIgnoresNilAndEmptyName(t *testing.T) {
	var r Registry
	r.Register("gzip", nil)
	r.Register("", &Plugin{Name: "anon", Version: 1})

	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0: a nil plugin and an empty name are both ignored", r.Len())
	}
	if _, ok := r.Lookup("gzip"); ok {
		t.Error("a nil plugin was registered")
	}
	if _, ok := r.Lookup(""); ok {
		t.Error("an empty name was registered")
	}
}

func TestRegistriesAreIndependent(t *testing.T) {
	var a, b Registry
	a.Register("gzip", &Plugin{Name: "gzip", Version: 1})

	if _, ok := b.Lookup("gzip"); ok {
		t.Error("a registration in one Registry appeared in another; the map must not be shared")
	}
}
