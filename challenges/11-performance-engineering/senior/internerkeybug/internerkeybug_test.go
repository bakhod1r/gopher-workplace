package internerkeybug

import "testing"

func TestInternKeepsPackagesApart(t *testing.T) {
	in := NewInterner()
	a := in.Intern("a.Foo")
	b := in.Intern("b.Foo")
	if a != "a.Foo" || b != "b.Foo" {
		t.Errorf("Intern = %q, %q, want \"a.Foo\", \"b.Foo\" — same method name, different packages", a, b)
	}
	if in.Len() != 2 {
		t.Errorf("Len = %d, want 2", in.Len())
	}
}

func TestInternDeduplicates(t *testing.T) {
	in := NewInterner()
	if got := in.Intern("pkg.Handler"); got != "pkg.Handler" {
		t.Errorf("Intern = %q, want \"pkg.Handler\"", got)
	}
	if got := in.Intern("pkg.Handler"); got != "pkg.Handler" {
		t.Errorf("Intern = %q, want \"pkg.Handler\"", got)
	}
	if in.Len() != 1 {
		t.Errorf("Len = %d, want 1 — the same name must intern once", in.Len())
	}
}

func TestInternReturnsOneSharedCopy(t *testing.T) {
	in := NewInterner()
	first := in.Intern("pkg.Handler")
	dup := in.Intern(string([]byte("pkg.Handler")))
	if dup != first {
		t.Errorf("Intern = %q, want %q", dup, first)
	}
}

func TestInternNameWithoutPackage(t *testing.T) {
	in := NewInterner()
	if got := in.Intern("main"); got != "main" {
		t.Errorf("Intern = %q, want \"main\"", got)
	}
}

func TestInternNestedQualifier(t *testing.T) {
	in := NewInterner()
	x := in.Intern("net/http.(*conn).serve")
	y := in.Intern("internal/pool.(*conn).serve")
	if x == y {
		t.Errorf("two distinct symbols interned to the same string: %q", x)
	}
	if in.Len() != 2 {
		t.Errorf("Len = %d, want 2", in.Len())
	}
}
