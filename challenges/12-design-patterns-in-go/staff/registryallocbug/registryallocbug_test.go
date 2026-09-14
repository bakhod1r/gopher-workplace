package registryallocbug

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
)

func codec(name string) Codec {
	return CodecFunc(func(s string) string { return name + "(" + s + ")" })
}

func filled(t *testing.T, n int) *Registry {
	t.Helper()

	r := New()
	for i := range n {
		name := fmt.Sprintf("codec-%04d", i)
		if err := r.Register(name, codec(name)); err != nil {
			t.Fatalf("Register(%s) err = %v", name, err)
		}
	}
	return r
}

func TestRegisterAndLookup(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	c, ok := r.Lookup("gzip")
	if !ok {
		t.Fatal("Lookup ok = false, want true")
	}
	if got := c.Encode("hi"); got != "gzip(hi)" {
		t.Errorf("Encode = %q, want gzip(hi)", got)
	}
}

func TestLookupUnknown(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	c, ok := r.Lookup("brotli")
	if ok {
		t.Error("ok = true, want false")
	}
	if c != nil {
		t.Errorf("codec = %v, want nil", c)
	}
}

func TestLookupOnEmptyRegistry(t *testing.T) {
	if _, ok := New().Lookup("gzip"); ok {
		t.Error("ok = true, want false")
	}
}

func TestLookupFindsEveryRegistration(t *testing.T) {
	r := filled(t, 64)

	for i := range 64 {
		name := fmt.Sprintf("codec-%04d", i)
		c, ok := r.Lookup(name)
		if !ok {
			t.Fatalf("Lookup(%s) ok = false", name)
		}
		if got := c.Encode("x"); got != name+"(x)" {
			t.Fatalf("Lookup(%s) returned %q: wrong codec", name, got)
		}
	}
}

func TestLookupNamesNotInTheRegistry(t *testing.T) {
	r := filled(t, 64)

	for _, name := range []string{"", "codec", "codec-9999", "zzz", "codec-0000x"} {
		if _, ok := r.Lookup(name); ok {
			t.Errorf("Lookup(%q) ok = true, want false", name)
		}
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	r := New()
	r.Register("gzip", codec("first"))

	if err := r.Register("gzip", codec("second")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("err = %v, want ErrDuplicate", err)
	}
	if c, _ := r.Lookup("gzip"); c.Encode("x") != "first(x)" {
		t.Error("the original codec must survive a duplicate registration")
	}
}

func TestEncode(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	got, err := r.Encode("gzip", "hi")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "gzip(hi)" {
		t.Errorf("Encode = %q, want gzip(hi)", got)
	}

	if _, err := r.Encode("brotli", "hi"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestNamesAreSorted(t *testing.T) {
	r := New()
	for _, n := range []string{"zstd", "gzip", "br"} {
		r.Register(n, codec(n))
	}

	if got := r.Names(); !slices.Equal(got, []string{"br", "gzip", "zstd"}) {
		t.Errorf("Names = %v, want [br gzip zstd]", got)
	}
}

func TestLen(t *testing.T) {
	if got := filled(t, 10).Len(); got != 10 {
		t.Errorf("Len = %d, want 10", got)
	}
}

// The difficulty dial: allocations per Lookup at two registry sizes. The
// constant part must be nothing, and — the real assertion — growing the registry
// by 16x must not change it.
func TestLookupCostDoesNotGrowWithTheRegistry(t *testing.T) {
	const (
		small   = 32
		large   = 512
		ceiling = 0.0 // allocations per Lookup, either size
	)

	measure := func(n int) float64 {
		r := filled(t, n)
		name := fmt.Sprintf("codec-%04d", n/2)
		if _, ok := r.Lookup(name); !ok {
			t.Fatalf("Lookup(%s) ok = false", name)
		}
		return testing.AllocsPerRun(2000, func() {
			r.Lookup(name)
		})
	}

	gotSmall := measure(small)
	gotLarge := measure(large)

	if gotSmall > ceiling || gotLarge > ceiling {
		t.Errorf("Lookup allocates %.1f objects with %d codecs and %.1f with %d, want at most %.1f: a lookup must not build anything",
			gotSmall, small, gotLarge, large, ceiling)
	}
	if gotLarge > gotSmall {
		t.Errorf("Lookup allocates %.1f with %d codecs but %.1f with %d: per-request cost must not depend on registry size",
			gotLarge, large, gotSmall, small)
	}
}

func TestMissingLookupIsAlsoAllocationFree(t *testing.T) {
	const ceiling = 0.0

	r := filled(t, 256)
	got := testing.AllocsPerRun(2000, func() {
		r.Lookup("nothing-registered-under-this")
	})

	if got > ceiling {
		t.Errorf("a failed Lookup allocates %.1f objects, want at most %.1f", got, ceiling)
	}
}

func TestConcurrentLookups(t *testing.T) {
	r := filled(t, 128)

	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			name := fmt.Sprintf("codec-%04d", i*8)
			for range 100 {
				if _, ok := r.Lookup(name); !ok {
					t.Errorf("Lookup(%s) ok = false", name)
					return
				}
			}
		}()
	}
	wg.Wait()
}
