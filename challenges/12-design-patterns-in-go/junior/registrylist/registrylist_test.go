package registrylist

import (
	"slices"
	"testing"
)

func seeded() *Registry {
	r := &Registry{}
	r.Register("zstd", 3)
	r.Register("gzip", 6)
	r.Register("brotli", 4)
	r.Register("gzip-fast", 1)
	return r
}

func TestNamesSorted(t *testing.T) {
	got := seeded().Names()
	want := []string{"brotli", "gzip", "gzip-fast", "zstd"}
	if !slices.Equal(got, want) {
		t.Errorf("Names() = %v, want %v (ascending order, whatever order they were registered in)", got, want)
	}
}

func TestNamesOnEmptyRegistryIsEmptyNotNil(t *testing.T) {
	var r Registry
	got := r.Names()
	if got == nil {
		t.Fatal("Names() on an empty Registry = nil, want an empty non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("Names() = %v, want []", got)
	}
}

func TestNamesIgnoresRegistrationOrder(t *testing.T) {
	a := &Registry{}
	for _, n := range []string{"c", "a", "b"} {
		a.Register(n, 1)
	}
	b := &Registry{}
	for _, n := range []string{"b", "c", "a"} {
		b.Register(n, 1)
	}
	if !slices.Equal(a.Names(), b.Names()) {
		t.Errorf("Names() = %v and %v for the same set registered in different orders", a.Names(), b.Names())
	}
}

func TestNamesReflectsReplacement(t *testing.T) {
	r := seeded()
	r.Register("gzip", 9)
	got := r.Names()
	want := []string{"brotli", "gzip", "gzip-fast", "zstd"}
	if !slices.Equal(got, want) {
		t.Errorf("Names() = %v, want %v: re-registering a name must not duplicate it", got, want)
	}
}

func TestNamesResultIsIndependent(t *testing.T) {
	r := seeded()
	got := r.Names()
	got[0] = "clobbered"

	if again := r.Names(); again[0] != "brotli" {
		t.Errorf("Names()[0] = %q after the caller modified an earlier result, want \"brotli\"", again[0])
	}
}

func TestNamesWithPrefix(t *testing.T) {
	r := seeded()
	cases := []struct {
		prefix string
		want   []string
	}{
		{"g", []string{"gzip", "gzip-fast"}},
		{"gzip", []string{"gzip", "gzip-fast"}},
		{"gzip-", []string{"gzip-fast"}},
		{"", []string{"brotli", "gzip", "gzip-fast", "zstd"}},
		{"x", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.prefix, func(t *testing.T) {
			got := r.NamesWithPrefix(tc.prefix)
			if got == nil {
				t.Fatalf("NamesWithPrefix(%q) = nil, want an empty non-nil slice", tc.prefix)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("NamesWithPrefix(%q) = %v, want %v", tc.prefix, got, tc.want)
			}
		})
	}
}

func TestNamesWithPrefixOnEmptyRegistry(t *testing.T) {
	var r Registry
	got := r.NamesWithPrefix("g")
	if got == nil || len(got) != 0 {
		t.Errorf("NamesWithPrefix(\"g\") = %v, want an empty non-nil slice", got)
	}
}

func TestLookupStillWorks(t *testing.T) {
	r := seeded()
	if level, ok := r.Lookup("gzip"); !ok || level != 6 {
		t.Errorf("Lookup(\"gzip\") = %d, %v, want 6, true", level, ok)
	}
}
