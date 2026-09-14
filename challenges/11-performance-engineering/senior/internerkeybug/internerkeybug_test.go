package internerkeybug

import (
	"reflect"
	"testing"
)

func TestInternShortStrings(t *testing.T) {
	in := New()
	if got := in.Intern([]byte("a")); got != "a" {
		t.Errorf("Intern = %q, want %q", got, "a")
	}
	if got := in.Intern([]byte("b")); got != "b" {
		t.Errorf("Intern = %q, want %q", got, "b")
	}
	if in.Len() != 2 {
		t.Errorf("Len = %d, want 2", in.Len())
	}
}

func TestRepeatsAreDeduplicated(t *testing.T) {
	in := New()
	in.Intern([]byte("http_requests_total"))
	in.Intern([]byte("http_requests_total"))
	if in.Len() != 1 {
		t.Errorf("Len = %d, want 1", in.Len())
	}
}

func TestSharedPrefixesStayDistinct(t *testing.T) {
	in := New()
	a := in.Intern([]byte("http_requests_total"))
	b := in.Intern([]byte("http_requests_failed"))
	if a != "http_requests_total" {
		t.Errorf("Intern = %q, want %q", a, "http_requests_total")
	}
	if b != "http_requests_failed" {
		t.Errorf("Intern = %q, want %q — inputs sharing a prefix collided on the map key", b, "http_requests_failed")
	}
	if in.Len() != 2 {
		t.Errorf("Len = %d, want 2", in.Len())
	}
}

func TestInternAllOrder(t *testing.T) {
	in := New()
	got := in.InternAll([][]byte{[]byte("alpha_one"), []byte("alpha_two"), []byte("alpha_one")})
	want := []string{"alpha_one", "alpha_two", "alpha_one"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("InternAll = %v, want %v", got, want)
	}
}

func TestEmptyInput(t *testing.T) {
	in := New()
	if got := in.Intern(nil); got != "" {
		t.Errorf("Intern(nil) = %q, want empty", got)
	}
}
