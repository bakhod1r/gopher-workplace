package registryunregister

import (
	"errors"
	"slices"
	"sync"
	"testing"
)

func codec(name string) Codec {
	return CodecFunc(func(s string) string { return name + "(" + s + ")" })
}

func TestRegisterThenLookup(t *testing.T) {
	r := New()

	if err := r.Register("gzip", codec("gzip")); err != nil {
		t.Fatalf("Register err = %v, want nil", err)
	}

	c, ok := r.Lookup("gzip")
	if !ok {
		t.Fatal("Lookup ok = false, want true")
	}
	if got := c.Encode("hi"); got != "gzip(hi)" {
		t.Errorf("Encode = %q, want %q", got, "gzip(hi)")
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	r := New()
	r.Register("gzip", codec("first"))

	if err := r.Register("gzip", codec("second")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("err = %v, want ErrDuplicate", err)
	}

	c, _ := r.Lookup("gzip")
	if got := c.Encode("hi"); got != "first(hi)" {
		t.Errorf("Encode = %q, want the original codec to survive", got)
	}
}

func TestRegisterRejectsEmptyName(t *testing.T) {
	r := New()

	if err := r.Register("", codec("x")); !errors.Is(err, ErrEmptyName) {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0", r.Len())
	}
}

func TestRegisterRejectsNilCodec(t *testing.T) {
	r := New()

	if err := r.Register("gzip", nil); !errors.Is(err, ErrNilCodec) {
		t.Errorf("err = %v, want ErrNilCodec", err)
	}
	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0", r.Len())
	}
}

func TestLookupUnknown(t *testing.T) {
	r := New()

	c, ok := r.Lookup("brotli")
	if ok {
		t.Error("ok = true, want false")
	}
	if c != nil {
		t.Errorf("codec = %v, want nil", c)
	}
}

func TestUnregisterRemoves(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	if !r.Unregister("gzip") {
		t.Error("Unregister = false, want true")
	}
	if _, ok := r.Lookup("gzip"); ok {
		t.Error("Lookup found a codec after Unregister")
	}
	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0", r.Len())
	}
}

func TestUnregisterUnknownIsNotAnError(t *testing.T) {
	r := New()

	if r.Unregister("gzip") {
		t.Error("Unregister of an unknown name = true, want false")
	}
}

func TestUnregisterTwice(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	if !r.Unregister("gzip") {
		t.Fatal("first Unregister = false, want true")
	}
	if r.Unregister("gzip") {
		t.Error("second Unregister = true, want false")
	}
}

func TestNameIsReusableAfterUnregister(t *testing.T) {
	r := New()
	r.Register("gzip", codec("first"))
	r.Unregister("gzip")

	if err := r.Register("gzip", codec("second")); err != nil {
		t.Fatalf("Register after Unregister err = %v, want nil", err)
	}

	c, _ := r.Lookup("gzip")
	if got := c.Encode("hi"); got != "second(hi)" {
		t.Errorf("Encode = %q, want the new codec", got)
	}
}

func TestUnregisterLeavesOthersAlone(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))
	r.Register("deflate", codec("deflate"))

	r.Unregister("gzip")

	if _, ok := r.Lookup("deflate"); !ok {
		t.Error("deflate disappeared with gzip")
	}
	if r.Len() != 1 {
		t.Errorf("Len = %d, want 1", r.Len())
	}
}

func TestNamesAreSorted(t *testing.T) {
	r := New()
	for _, n := range []string{"zstd", "gzip", "deflate", "br"} {
		r.Register(n, codec(n))
	}

	got := r.Names()
	want := []string{"br", "deflate", "gzip", "zstd"}
	if !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
}

func TestNamesExcludesUnregistered(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))
	r.Register("deflate", codec("deflate"))

	r.Unregister("gzip")

	if got := r.Names(); !slices.Equal(got, []string{"deflate"}) {
		t.Errorf("Names = %v, want [deflate]", got)
	}
}

func TestNamesOnEmptyRegistry(t *testing.T) {
	got := New().Names()

	if got == nil {
		t.Error("Names = nil, want an empty slice")
	}
	if len(got) != 0 {
		t.Errorf("Names = %v, want empty", got)
	}
}

func TestEncode(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	got, err := r.Encode("gzip", "hi")
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got != "gzip(hi)" {
		t.Errorf("Encode = %q, want %q", got, "gzip(hi)")
	}
}

func TestEncodeUnknownName(t *testing.T) {
	r := New()

	got, err := r.Encode("brotli", "hi")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
	if got != "" {
		t.Errorf("result = %q, want empty: the input must not come back unencoded", got)
	}
}

func TestEncodeAfterUnregister(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))
	r.Unregister("gzip")

	if _, err := r.Encode("gzip", "hi"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestConcurrentUse(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch i % 4 {
			case 0:
				r.Register("tmp", codec("tmp"))
			case 1:
				r.Unregister("tmp")
			case 2:
				r.Lookup("gzip")
			default:
				r.Names()
			}
		}()
	}
	wg.Wait()

	if _, ok := r.Lookup("gzip"); !ok {
		t.Error("gzip went missing under concurrent use")
	}
}
