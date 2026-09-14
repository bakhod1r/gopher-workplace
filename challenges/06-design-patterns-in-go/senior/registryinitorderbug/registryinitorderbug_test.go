package registryinitorderbug

import (
	"errors"
	"slices"
	"testing"
)

func codec(name string) Codec {
	return CodecFunc(func(s string) string { return name + "(" + s + ")" })
}

func TestRegisterAndLookup(t *testing.T) {
	r := New()
	if err := r.Register("gzip", codec("gzip")); err != nil {
		t.Fatalf("Register err = %v", err)
	}

	c, ok := r.Lookup("gzip")
	if !ok {
		t.Fatal("Lookup ok = false, want true")
	}
	if got := c.Encode("hi"); got != "gzip(hi)" {
		t.Errorf("Encode = %q, want gzip(hi)", got)
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	if err := r.Register("gzip", codec("other")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("err = %v, want ErrDuplicate", err)
	}
}

func TestNames(t *testing.T) {
	r := New()
	for _, n := range []string{"zstd", "gzip", "br"} {
		r.Register(n, codec(n))
	}

	if got := r.Names(); !slices.Equal(got, []string{"br", "gzip", "zstd"}) {
		t.Errorf("Names = %v, want [br gzip zstd]", got)
	}
}

func TestFallbackSetAfterRegistration(t *testing.T) {
	r := New()
	r.Register("noop", codec("noop"))
	r.SetFallback("noop")

	c, ok := r.Get("unregistered")
	if !ok {
		t.Fatal("Get ok = false, want the fallback")
	}
	if got := c.Encode("hi"); got != "noop(hi)" {
		t.Errorf("Encode = %q, want noop(hi)", got)
	}
}

func TestFallbackSetBeforeRegistration(t *testing.T) {
	r := New()

	// The init functions ran in this order today. Tomorrow they may not.
	r.SetFallback("noop")
	r.Register("noop", codec("noop"))

	c, ok := r.Get("unregistered")
	if !ok {
		t.Fatal("Get ok = false: the fallback registered after it was named")
	}
	if got := c.Encode("hi"); got != "noop(hi)" {
		t.Errorf("Encode = %q, want noop(hi)", got)
	}
}

func TestFallbackOrderDoesNotMatter(t *testing.T) {
	before, after := New(), New()

	before.SetFallback("noop")
	before.Register("noop", codec("noop"))

	after.Register("noop", codec("noop"))
	after.SetFallback("noop")

	first, _ := before.Encode("unregistered", "hi")
	second, _ := after.Encode("unregistered", "hi")

	if first != second {
		t.Errorf("results differ by registration order: %q vs %q", first, second)
	}
}

func TestEncodeUsesTheFallback(t *testing.T) {
	r := New()
	r.SetFallback("noop")
	r.Register("noop", codec("noop"))

	got, err := r.Encode("brotli", "hi")
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got != "noop(hi)" {
		t.Errorf("Encode = %q, want noop(hi)", got)
	}
}

func TestRegisteredCodecBeatsTheFallback(t *testing.T) {
	r := New()
	r.SetFallback("noop")
	r.Register("noop", codec("noop"))
	r.Register("gzip", codec("gzip"))

	got, err := r.Encode("gzip", "hi")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got != "gzip(hi)" {
		t.Errorf("Encode = %q, want gzip(hi)", got)
	}
}

func TestNoFallbackConfigured(t *testing.T) {
	r := New()
	r.Register("gzip", codec("gzip"))

	if _, ok := r.Get("brotli"); ok {
		t.Error("Get ok = true with no fallback configured")
	}
	if _, err := r.Encode("brotli", "hi"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestFallbackNamingACodecThatNeverRegisters(t *testing.T) {
	r := New()
	r.SetFallback("never")
	r.Register("gzip", codec("gzip"))

	if _, ok := r.Get("brotli"); ok {
		t.Error("Get ok = true, want false: the named fallback does not exist")
	}
	if _, err := r.Encode("brotli", "hi"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestFallbackNameIsRecorded(t *testing.T) {
	r := New()
	r.SetFallback("noop")

	if got := r.FallbackName(); got != "noop" {
		t.Errorf("FallbackName = %q, want noop", got)
	}
}

func TestFallbackCanBeChanged(t *testing.T) {
	r := New()
	r.Register("a", codec("a"))
	r.Register("b", codec("b"))

	r.SetFallback("a")
	if got, _ := r.Encode("x", "hi"); got != "a(hi)" {
		t.Errorf("Encode = %q, want a(hi)", got)
	}

	r.SetFallback("b")
	if got, _ := r.Encode("x", "hi"); got != "b(hi)" {
		t.Errorf("Encode = %q, want b(hi)", got)
	}
}

func TestFallbackClearedByNamingNothing(t *testing.T) {
	r := New()
	r.Register("noop", codec("noop"))
	r.SetFallback("noop")

	r.SetFallback("")

	if _, ok := r.Get("brotli"); ok {
		t.Error("Get ok = true after the fallback was cleared")
	}
}

func TestLateRegistrationOfTheFallbackTakesEffect(t *testing.T) {
	r := New()
	r.SetFallback("noop")

	if _, ok := r.Get("x"); ok {
		t.Error("Get ok = true before the fallback registered")
	}

	r.Register("noop", codec("noop"))

	if _, ok := r.Get("x"); !ok {
		t.Error("Get ok = false after the fallback registered")
	}
}
